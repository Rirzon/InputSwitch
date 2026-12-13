const { execFile } = require('node:child_process');
const { join } = require('node:path');
const { promisify } = require('node:util');
const { readFileSync } = require('node:fs');

const run = promisify(execFile);
const defaults = { display: 'primary', port_a: 15, port_b: 17, mode: 'toggle', automatic_image: true };
const images = { 15: 'dp1', 16: 'dp2', 17: 'hdmi1', 18: 'hdmi2', 1: 'vga', 2: 'vga', 3: 'dvi', 4: 'dvi', 27: 'usb' };
const action = 'com.rirzon.inputswitch.switch';
const options = {};
for (let i = 2; i + 1 < process.argv.length; i += 2) options[process.argv[i]] = process.argv[i + 1];
const port = Number(options['-port']);
if (!Number.isInteger(port) || port < 1 || port > 65535 || !options['-pluginUUID'] || !options['-registerEvent']) process.exit(1);
const ws = new WebSocket(`ws://127.0.0.1:${port}`);
let queue = Promise.resolve();
let pending = false;
const settingsByContext = new Map();

function send(event, context, payload) {
  if (ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ event, context, payload }));
}
function status(context, payload) { send('sendToPropertyInspector', context, payload); }
function report(context, error, alert = false) {
  const message = error instanceof Error ? error.message : String(error);
  if (alert) send('showAlert', context);
  status(context, { status: message, error: true });
}
function config(value) {
  const s = { ...defaults, ...value };
  if (typeof s.display !== 'string' || !s.display || s.display.length > 64) throw Error('Select a valid display.');
  if (!['toggle', 'a', 'b'].includes(s.mode)) throw Error('Select a valid action mode.');
  for (const key of ['port_a', 'port_b']) {
    if (!Number.isInteger(s[key]) || s[key] < 1 || s[key] > 65535) throw Error('Enter a valid input code.');
  }
  if (s.port_a === s.port_b) throw Error('Select two different input codes.');
  return s;
}
async function core(args) {
  const result = await run(join(__dirname, 'InputSwitch.exe'), args, { windowsHide: true, timeout: 15000, maxBuffer: 262144 });
  let data;
  try { data = JSON.parse(result.stdout); } catch { throw Error('The input engine did not return a valid response.'); }
  if (data.error) throw Error(data.error);
  return data;
}
function image(context, value) {
  const name = images[value] || 'key';
  const data = readFileSync(join(__dirname, 'assets', `${name}@2x.png`)).toString('base64');
  send('setImage', context, { image: `data:image/png;base64,${data}`, target: 0 });
}
function schedule(fn) { queue = queue.then(fn).catch(() => {}); }
ws.addEventListener('open', () => ws.send(JSON.stringify({ event: options['-registerEvent'], uuid: options['-pluginUUID'] })));
ws.addEventListener('message', ({ data }) => {
  let m;
  try { m = JSON.parse(data); } catch { return; }
  if (m.action !== action || typeof m.context !== 'string') return;
  const context = m.context;
  const p = m.payload || {};
  if (m.event === 'willAppear' || m.event === 'didReceiveSettings') {
    settingsByContext.set(context, p.settings || {});
    if (p.settings?.automatic_image === false) send('setImage', context, { target: 0 });
  } else if (m.event === 'willDisappear') {
    settingsByContext.delete(context);
  } else if (m.event === 'sendToPlugin' && p.request === 'scan') {
    schedule(async () => {
      try { status(context, { ...await core(['scan-json']), status: 'Scan complete.' }); }
      catch (e) { report(context, e); }
    });
  } else if (m.event === 'keyDown') {
    if (pending) { report(context, 'An input operation is in progress.', true); return; }
    pending = true;
    schedule(async () => {
      try {
        const s = config(p.settings || settingsByContext.get(context) || {});
        const result = await core(['switch', s.display, String(s.port_a), String(s.port_b), s.mode]);
        if (s.automatic_image) image(context, result.port);
        status(context, { status: result.status });
      } catch (e) { report(context, e, true); }
      finally { pending = false; }
    });
  }
});
ws.addEventListener('close', () => process.exit(0));
ws.addEventListener('error', () => process.exit(1));
