// Build UI React lalu salin aset yang dibutuhkan ke go-app/web.
const fs = require('fs');
const path = require('path');
const { execSync } = require('child_process');
// Berdiri sendiri kalau go-app punya folder ui; kalau tidak, pakai proyek induk.
const root = fs.existsSync(path.join(__dirname, 'ui')) ? __dirname : path.join(__dirname, '..');
const web = path.join(__dirname, 'web');
fs.rmSync(web, { recursive: true, force: true });
execSync('npx vite build ui --emptyOutDir --outDir ' + JSON.stringify(path.join(web, 'app')), { cwd: root, stdio: 'inherit' });
fs.cpSync(path.join(root, 'sdk', 'RLogo.png'), path.join(web, 'sdk', 'RLogo.png'));
for (const id of fs.readdirSync(path.join(root, 'games'))) {
  const dir = path.join(root, 'games', id);
  const manifest = JSON.parse(fs.readFileSync(path.join(dir, 'manifest.json'), 'utf8'));
  for (const file of ['manifest.json', manifest.thumb]) {
    if (file) fs.cpSync(path.join(dir, file), path.join(web, 'games', id, file));
  }
}
console.log('UI siap di go-app/web');
