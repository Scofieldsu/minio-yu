import { computed, reactive, ref } from 'vue';
import * as storageApi from '@/api/storage';
import { errMsg } from '@/api/http';

export type UploadStatus = 'pending' | 'uploading' | 'done' | 'error' | 'canceled';

export interface UploadTask {
  id: number;
  batch: number;
  bucket: string;
  key: string;
  name: string;
  size: number;
  file: File;
  loaded: number;
  status: UploadStatus;
  error: string;
  settled: boolean;
  controller: AbortController | null;
}

const ACTIVE: UploadStatus[] = ['pending', 'uploading'];

/**
 * 上传队列：PUT 到控制台转发给 MinIO，并发 concurrency 个；上传记录由服务端自己写。
 * 同一批次全部结束（含重试后再次结束）时回调一次 onBatchSettled，只带本轮新完成的 key，用于刷新列表。
 */
export function useUploadQueue(
  onBatchSettled: (bucket: string, keys: string[]) => void,
  concurrency = 3,
) {
  const tasks = ref<UploadTask[]>([]);
  let nextId = 1;
  let batchSeq = 0;
  let running = 0;

  function enqueue(bucket: string, files: Array<{ file: File; key: string }>) {
    const batch = ++batchSeq;
    for (const { file, key } of files) {
      tasks.value.push(
        reactive({
          id: nextId++,
          batch,
          bucket,
          key,
          name: key.split('/').pop() || key,
          size: file.size,
          file,
          loaded: 0,
          status: 'pending',
          error: '',
          settled: false,
          controller: null,
        }) as UploadTask,
      );
    }
    pump();
  }

  function pump() {
    while (running < concurrency) {
      const t = tasks.value.find((x) => x.status === 'pending');
      if (!t) break;
      void start(t);
    }
  }

  async function start(t: UploadTask) {
    running++;
    t.status = 'uploading';
    t.loaded = 0;
    t.error = '';
    const controller = new AbortController();
    t.controller = controller;
    try {
      await storageApi.uploadObject(t.bucket, t.key, t.file, {
        signal: controller.signal,
        onProgress: (loaded) => (t.loaded = loaded),
      });
      t.loaded = t.size;
      t.status = 'done';
    } catch (err) {
      // cancel() 可能在 await 期间改了状态
      if ((t.status as UploadStatus) !== 'canceled') {
        t.status = 'error';
        t.error = errMsg(err);
      }
    } finally {
      t.controller = null;
      running--;
      settle(t.batch);
      pump();
    }
  }

  function settle(batch: number) {
    const group = tasks.value.filter((t) => t.batch === batch);
    if (group.some((t) => ACTIVE.includes(t.status))) return;
    const fresh = group.filter((t) => t.status === 'done' && !t.settled);
    if (!fresh.length) return;
    fresh.forEach((t) => (t.settled = true));
    onBatchSettled(
      fresh[0].bucket,
      fresh.map((t) => t.key),
    );
  }

  function cancel(t: UploadTask) {
    if (!ACTIVE.includes(t.status)) return;
    const wasPending = t.status === 'pending';
    t.status = 'canceled';
    t.controller?.abort();
    if (wasPending) settle(t.batch);
  }

  function retry(t: UploadTask) {
    if (t.status !== 'error' && t.status !== 'canceled') return;
    t.status = 'pending';
    t.error = '';
    pump();
  }

  function cancelAll() {
    tasks.value.filter((t) => ACTIVE.includes(t.status)).forEach(cancel);
  }

  function retryFailed() {
    tasks.value.filter((t) => t.status === 'error').forEach(retry);
  }

  function clearFinished() {
    tasks.value = tasks.value.filter((t) => ACTIVE.includes(t.status) || t.status === 'error');
  }

  function clearAll() {
    tasks.value = tasks.value.filter((t) => ACTIVE.includes(t.status));
  }

  const counts = computed(() => {
    const c = { pending: 0, uploading: 0, done: 0, error: 0, canceled: 0 } as Record<
      UploadStatus,
      number
    >;
    tasks.value.forEach((t) => c[t.status]++);
    return c;
  });

  const active = computed(() => counts.value.pending + counts.value.uploading > 0);

  /** 进行中这一轮的总体进度（按字节） */
  const percent = computed(() => {
    const list = tasks.value.filter((t) => t.status !== 'canceled');
    const total = list.reduce((s, t) => s + t.size, 0);
    if (!total) return list.length && list.every((t) => t.status === 'done') ? 100 : 0;
    return Math.floor(
      (list.reduce((s, t) => s + (t.status === 'done' ? t.size : t.loaded), 0) / total) * 100,
    );
  });

  return {
    tasks,
    counts,
    active,
    percent,
    enqueue,
    cancel,
    retry,
    cancelAll,
    retryFailed,
    clearFinished,
    clearAll,
  };
}

export type UploadQueue = ReturnType<typeof useUploadQueue>;

/** 拖拽进来的文件/文件夹展开成 { 文件, 相对路径 }；必须在 drop 事件里同步调用（之后 DataTransfer 失效） */
export function collectDropped(dt: DataTransfer): Promise<Array<{ file: File; path: string }>> {
  const entries = Array.from(dt.items)
    .filter((i) => i.kind === 'file')
    .map((i) => i.webkitGetAsEntry?.())
    .filter((e): e is FileSystemEntry => !!e);
  if (!entries.length) {
    return Promise.resolve(Array.from(dt.files).map((file) => ({ file, path: file.name })));
  }
  const out: Array<{ file: File; path: string }> = [];

  async function walk(entry: FileSystemEntry, dir: string): Promise<void> {
    if (entry.isFile) {
      const file = await new Promise<File>((resolve, reject) =>
        (entry as FileSystemFileEntry).file(resolve, reject),
      );
      out.push({ file, path: dir + file.name });
      return;
    }
    const reader = (entry as FileSystemDirectoryEntry).createReader();
    // readEntries 每次最多返回一部分，读到空数组为止
    for (;;) {
      const batch = await new Promise<FileSystemEntry[]>((resolve, reject) =>
        reader.readEntries(resolve, reject),
      );
      if (!batch.length) break;
      for (const child of batch) await walk(child, `${dir}${entry.name}/`);
    }
  }

  return entries.reduce((p, e) => p.then(() => walk(e, '')), Promise.resolve()).then(() => out);
}
