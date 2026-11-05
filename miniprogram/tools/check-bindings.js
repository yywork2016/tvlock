const fs = require('fs');
const path = require('path');

const pagesDir = path.join(process.cwd(), 'pages');
const problems = [];

function escapeRe(text) {
  return text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

for (const page of fs.readdirSync(pagesDir)) {
  const dir = path.join(pagesDir, page);
  if (!fs.statSync(dir).isDirectory()) continue;
  const wxml = path.join(dir, page + '.wxml');
  const js = path.join(dir, page + '.js');
  if (!fs.existsSync(wxml) || !fs.existsSync(js)) continue;

  const tpl = fs.readFileSync(wxml, 'utf8');
  const code = fs.readFileSync(js, 'utf8');

  const handlers = new Set();
  const bindRe = /bind(?:tap|change|input|confirm|longpress|blur|focus|submit)="([A-Za-z0-9_]+)"/g;
  let match;
  while ((match = bindRe.exec(tpl)) !== null) handlers.add(match[1]);
  for (const handler of handlers) {
    const re = new RegExp('(^|[^A-Za-z0-9_])' + escapeRe(handler) + '\\s*[(]', 'm');
    if (!re.test(code)) problems.push(page + ': missing handler ' + handler);
  }

  const dataStart = code.indexOf('data: {');
  const dataBlock = dataStart >= 0 ? code.slice(dataStart, code.indexOf('\n  },', dataStart)) : '';
  const declared = new Set(['index', 'item', 'true', 'false', 'null']);
  // wx:for-item / wx:for-index 会引入局部变量（如 feature），不是页面 data，别误报。
  const localRe = /wx:for-(?:item|index)="([A-Za-z_][A-Za-z0-9_]*)"/g;
  while ((match = localRe.exec(tpl)) !== null) declared.add(match[1]);
  const keyRe = /^\s{4}([A-Za-z_][A-Za-z0-9_]*):/gm;
  let key;
  while ((key = keyRe.exec(dataBlock)) !== null) declared.add(key[1]);

  const usedRe = /\{\{\s*([A-Za-z_][A-Za-z0-9_]*)\s*[\s.}\[!=<>&|+]/g;
  while ((match = usedRe.exec(tpl)) !== null) {
    const name = match[1];
    if (declared.has(name)) continue;
    if (dataBlock.indexOf(name) >= 0) continue;
    problems.push(page + ': binding may be undeclared -> ' + name);
  }
}

if (problems.length) {
  console.log(problems.join('\n'));
  process.exit(1);
}
console.log('WXML/JS bindings OK');
