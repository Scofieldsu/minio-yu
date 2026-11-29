// 把 dist/ 复制到 Go 的 go:embed 目录；目标目录里的 .gitkeep 要保留，否则干净仓库里 embed 会失败
import { cpSync, existsSync, readdirSync, rmSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const src = join(root, 'dist');
const dest = resolve(root, '..', 'pkg', 'yuconsoleassets', 'dist');

if (!existsSync(join(src, 'index.html'))) {
  console.error(`embed: ${src}\\index.html not found, run "pnpm build" first`);
  process.exit(1);
}

for (const name of existsSync(dest) ? readdirSync(dest) : []) {
  if (name !== '.gitkeep') rmSync(join(dest, name), { recursive: true, force: true });
}
cpSync(src, dest, { recursive: true });
console.log(`embed: copied ${src} -> ${dest}`);
