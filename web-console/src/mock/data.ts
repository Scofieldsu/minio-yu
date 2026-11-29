/** 示例页用的演示数据（纯虚构）。时间都相对「现在」生成，「今日」统计永远有数。 */

export type TaskStatus = 'success' | 'failed' | 'running' | 'pending';

export interface DemoNode {
  id: string;
  name: string;
  ip: string;
  online: boolean;
  currentTask: string | null;
  cpu: number;
  mem: number;
  disk: number;
}

export interface DemoTask {
  id: string;
  name: string;
  type: 'build' | 'check' | 'sync' | 'report';
  owner: string;
  node: string;
  status: TaskStatus;
  progress: number;
  createdAt: number;
  duration: number;
  passed: number;
  failed: number;
}

export interface DemoLogLine {
  ts: number;
  level: 'INFO' | 'WARN' | 'ERROR' | 'DEBUG';
  text: string;
}

// 固定种子的伪随机：每次刷新数据一致，截图可复现
function seeded(seed: number) {
  let s = seed;
  return () => {
    s = (s * 9301 + 49297) % 233280;
    return s / 233280;
  };
}

const rand = seeded(20261128);
const pick = <T>(list: readonly T[]) => list[Math.floor(rand() * list.length)];

export const NODES: DemoNode[] = [
  { id: 'n1', name: 'node-alpha', ip: '10.0.0.11', online: true, currentTask: '夜间构建 #312', cpu: 62, mem: 58, disk: 41 },
  { id: 'n2', name: 'node-beta', ip: '10.0.0.12', online: true, currentTask: null, cpu: 18, mem: 36, disk: 63 },
  { id: 'n3', name: 'node-gamma', ip: '10.0.0.13', online: true, currentTask: '数据同步 #88', cpu: 47, mem: 71, disk: 82 },
  { id: 'n4', name: 'node-delta', ip: '10.0.0.14', online: false, currentTask: null, cpu: 0, mem: 0, disk: 0 },
  { id: 'n5', name: 'node-epsilon', ip: '10.0.0.15', online: true, currentTask: null, cpu: 9, mem: 22, disk: 35 },
  { id: 'n6', name: 'node-zeta', ip: '10.0.0.16', online: true, currentTask: null, cpu: 24, mem: 40, disk: 57 },
];

const TASK_NAMES: Record<DemoTask['type'], string[]> = {
  build: ['夜间构建', '主干构建', '发布包构建'],
  check: ['接口巡检', '页面巡检', '配置校验'],
  sync: ['数据同步', '镜像同步'],
  report: ['周报生成', '质量报表'],
};
const OWNERS = ['张三', '李四', '王五', '赵六'];

function makeTasks(): DemoTask[] {
  const now = Date.now();
  const list: DemoTask[] = [];
  for (let i = 0; i < 28; i++) {
    const type = pick(['build', 'check', 'sync', 'report'] as const);
    let status: TaskStatus = rand() < 0.22 ? 'failed' : 'success';
    if (i < 2) status = 'running';
    else if (i < 4) status = 'pending';
    const total = 20 + Math.floor(rand() * 60);
    const failed = status === 'failed' ? 1 + Math.floor(rand() * 4) : 0;
    list.push({
      id: `T${(1000 + 37 * (28 - i)).toString()}`,
      name: `${pick(TASK_NAMES[type])} #${300 - i}`,
      type,
      owner: pick(OWNERS),
      node: pick(NODES.filter((n) => n.online)).name,
      status,
      progress: status === 'running' ? 30 + Math.floor(rand() * 60) : status === 'pending' ? 0 : 100,
      createdAt: now - i * 47 * 60 * 1000 - Math.floor(rand() * 20) * 60 * 1000,
      duration: status === 'pending' ? 0 : 40 + Math.floor(rand() * 600),
      passed: status === 'pending' ? 0 : total - failed,
      failed,
    });
  }
  return list;
}

export const TASKS: DemoTask[] = makeTasks();

/** 最近 7 天成功 / 失败趋势 */
export function makeTrend() {
  const days: { date: string; success: number; failed: number }[] = [];
  const today = new Date();
  for (let i = 6; i >= 0; i--) {
    const d = new Date(today.getTime() - i * 86400000);
    days.push({
      date: `${d.getMonth() + 1}/${d.getDate()}`,
      success: 18 + Math.floor(rand() * 14),
      failed: Math.floor(rand() * 6),
    });
  }
  return days;
}

export const TREND = makeTrend();

const LOG_TEXTS: [DemoLogLine['level'], string][] = [
  ['INFO', '任务已领取，分配到 node-alpha'],
  ['INFO', '拉取代码：main@9f2c1ab'],
  ['DEBUG', '缓存命中 412 / 430'],
  ['INFO', '安装依赖完成，用时 18.4s'],
  ['WARN', '依赖 lodash 有新版本可用'],
  ['INFO', '执行步骤 2/5：编译'],
  ['INFO', '执行步骤 3/5：单元检查'],
  ['ERROR', '检查失败：order.spec.ts › 金额四舍五入'],
  ['INFO', '重试 1/2 …'],
  ['INFO', '重试通过'],
  ['INFO', '执行步骤 4/5：打包产物'],
  ['INFO', '执行步骤 5/5：上传产物 app-1.4.2.tgz'],
  ['INFO', '任务完成，耗时 4m12s'],
];

export function makeLogs(): DemoLogLine[] {
  const start = Date.now() - LOG_TEXTS.length * 9000;
  return LOG_TEXTS.map(([level, text], i) => ({ ts: start + i * 9000, level, text }));
}

export interface FlowChannel {
  id: string;
  type: 'chat' | 'mail' | 'webhook';
  name: string;
  target: string;
  events: string[];
  enabled: boolean;
}

export interface FlowSettings {
  basic: { name: string; owner: string; env: 'dev' | 'staging' | 'prod'; description: string };
  trigger: {
    mode: 'manual' | 'schedule' | 'push';
    cron: string;
    branches: string[];
    concurrency: number;
    retry: number;
  };
  notify: { consoleUrl: string; channels: FlowChannel[]; attachReport: boolean; retentionDays: number };
}

export function defaultFlowSettings(): FlowSettings {
  return {
    basic: { name: '主干流水线', owner: '张三', env: 'staging', description: '合并到主干后自动构建并做冒烟检查。' },
    trigger: { mode: 'schedule', cron: '0 2 * * *', branches: ['main', 'release/*'], concurrency: 2, retry: 1 },
    notify: {
      consoleUrl: 'https://console.example.com',
      channels: [
        { id: 'c1', type: 'chat', name: '研发群', target: 'https://chat.example.com/hook/demo', events: ['fail', 'error'], enabled: true },
        { id: 'c2', type: 'mail', name: '负责人邮件', target: 'owner@example.com', events: ['fail'], enabled: true },
        { id: 'c3', type: 'webhook', name: '工单系统', target: 'https://tickets.example.com/api/hook', events: ['success', 'fail'], enabled: false },
      ],
      attachReport: true,
      retentionDays: 30,
    },
  };
}
