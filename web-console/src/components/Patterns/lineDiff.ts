export type DiffOp = 'same' | 'add' | 'del';

export interface DiffLine {
  op: DiffOp;
  text: string;
  /** 旧文本里的行号（从 1 开始），新增行没有 */
  oldNo?: number;
  /** 新文本里的行号（从 1 开始），删除行没有 */
  newNo?: number;
}

// LCS 表按 (n+1)*(m+1) 分配；超过这个规模的中间段直接按「整段删除 + 整段新增」处理，避免卡死页面
const MAX_CELLS = 4_000_000;

export function splitLines(text: string): string[] {
  if (!text) return [];
  const lines = text.replace(/\r\n?/g, '\n').split('\n');
  if (lines[lines.length - 1] === '') lines.pop();
  return lines;
}

/** 逐行对比：先去掉首尾相同的行，中间段用 LCS 求最少改动 */
export function diffLines(oldText: string, newText: string): DiffLine[] {
  const a = splitLines(oldText);
  const b = splitLines(newText);
  let head = 0;
  while (head < a.length && head < b.length && a[head] === b[head]) head++;
  let endA = a.length;
  let endB = b.length;
  while (endA > head && endB > head && a[endA - 1] === b[endB - 1]) {
    endA--;
    endB--;
  }

  const out: DiffLine[] = [];
  for (let i = 0; i < head; i++) out.push({ op: 'same', text: a[i], oldNo: i + 1, newNo: i + 1 });
  diffMiddle(a, b, head, endA, head, endB, out);
  for (let i = endA, j = endB; i < a.length; i++, j++) {
    out.push({ op: 'same', text: a[i], oldNo: i + 1, newNo: j + 1 });
  }
  return out;
}

function diffMiddle(
  a: string[],
  b: string[],
  a0: number,
  a1: number,
  b0: number,
  b1: number,
  out: DiffLine[],
) {
  const n = a1 - a0;
  const m = b1 - b0;
  const pushDel = (i: number) => out.push({ op: 'del', text: a[i], oldNo: i + 1 });
  const pushAdd = (j: number) => out.push({ op: 'add', text: b[j], newNo: j + 1 });
  if (!n || !m || (n + 1) * (m + 1) > MAX_CELLS) {
    for (let i = a0; i < a1; i++) pushDel(i);
    for (let j = b0; j < b1; j++) pushAdd(j);
    return;
  }

  // lcs[i*w+j]：a[a0+i..a1) 与 b[b0+j..b1) 的最长公共子序列长度
  const w = m + 1;
  const lcs = new Uint32Array((n + 1) * w);
  for (let i = n - 1; i >= 0; i--) {
    for (let j = m - 1; j >= 0; j--) {
      lcs[i * w + j] =
        a[a0 + i] === b[b0 + j]
          ? lcs[(i + 1) * w + j + 1] + 1
          : Math.max(lcs[(i + 1) * w + j], lcs[i * w + j + 1]);
    }
  }

  let i = 0;
  let j = 0;
  while (i < n && j < m) {
    if (a[a0 + i] === b[b0 + j]) {
      out.push({ op: 'same', text: a[a0 + i], oldNo: a0 + i + 1, newNo: b0 + j + 1 });
      i++;
      j++;
    } else if (lcs[(i + 1) * w + j] >= lcs[i * w + j + 1]) {
      pushDel(a0 + i);
      i++;
    } else {
      pushAdd(b0 + j);
      j++;
    }
  }
  for (; i < n; i++) pushDel(a0 + i);
  for (; j < m; j++) pushAdd(b0 + j);
}
