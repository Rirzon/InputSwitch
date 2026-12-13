const defaults = { display: 'primary', port_a: 15, port_b: 17, mode: 'toggle', automatic_image: true };
const ports = [[15,'DisplayPort 1'],[16,'DisplayPort 2'],[17,'HDMI 1'],[18,'HDMI 2'],[27,'USB-C (common code)'],[3,'DVI 1'],[4,'DVI 2'],[1,'VGA 1'],[2,'VGA 2']];
const $ = id => document.getElementById(id);
let socket, context, action, values = {...defaults}, scanTimer;
const hex = n => `0x${Number(n).toString(16).toUpperCase().padStart(2,'0')}`;
function option(value, label) { return new Option(label, String(value)); }
function status(text, error = false) { $('status').textContent = text; $('status').classList.toggle('error', error); }
function send(event, payload) { if (socket?.readyState === WebSocket.OPEN) socket.send(JSON.stringify({ event, context, action, payload })); }
for (const side of ['a','b']) {
  const select = $(`port_${side}`);
  ports.forEach(([code,label]) => select.add(option(code, `${label} (${hex(code)})`)));
  select.add(option('custom','Custom code'));
}
function setPort(side, value) {
  const known = ports.some(([code]) => code === value);
  $(`port_${side}`).value = known ? String(value) : 'custom';
  $(`custom_${side}_row`).hidden = known;
  $(`custom_${side}`).value = hex(value);
}
function getPort(side) {
  const value = $(`port_${side}`).value;
  if (value !== 'custom') return Number(value);
  const code = $(`custom_${side}`).value.trim();
  if (!/^(0x[0-9a-f]{1,4}|[0-9]{1,5})$/i.test(code)) return NaN;
  return Number(code);
}
function showSettings(s) {
  values = {...defaults,...s};
  const display = $('display');
  if (![...display.options].some(x=>x.value===values.display)) display.add(option(values.display, `${values.display} (not currently available)`));
  display.value = values.display;
  $('mode').value = values.mode;
  $('automatic_image').checked = values.automatic_image !== false;
  setPort('a', values.port_a);
  setPort('b', values.port_b);
}
function save() {
  if (socket?.readyState !== WebSocket.OPEN) return;
  for (const side of ['a','b']) $(`custom_${side}_row`).hidden = $(`port_${side}`).value !== 'custom';
  const a = getPort('a'), b = getPort('b');
  if (![a,b].every(n=>Number.isInteger(n)&&n>=1&&n<=65535)||a===b) { status('Choose two different valid input codes.',true); return; }
  values = { display:$('display').value, mode:$('mode').value, port_a:a, port_b:b, automatic_image:$('automatic_image').checked };
  send('setSettings', values); status('Settings saved.');
}
function scan() {
  $('refresh').disabled = true; status('Scanning monitors...');
  send('sendToPlugin', { request:'scan' });
  clearTimeout(scanTimer); scanTimer=setTimeout(()=>{ $('refresh').disabled=false; status('No scan response. Try refreshing.',true); }, 18000);
}
function showMonitors(monitors) {
  const display=$('display'); const selected=values.display;
  display.replaceChildren(option('primary','Automatic (Primary)'));
  const groups=new Map();
  for (const m of monitors) if(m.readable){const group=groups.get(m.device)||[];group.push(m);groups.set(m.device,group);}
  for(const [device,group] of groups) {
    const label = `${device.replace(/^.*DISPLAY/i,'Display ')}${group[0].primary?' (Primary)':''} · ${group.length===1?group[0].description:'Multiple readable monitors'}`;
    display.add(option(device,label));
  }
  if (![...display.options].some(x=>x.value===selected)) display.add(option(selected,`${selected} (not currently available)`));
  display.value=selected;
  $('diagnostics').textContent=monitors.length?monitors.map(m=>`${m.device} | ${m.description}\n${m.readable?`Current input: ${hex(m.input)}`:'DDC/CI input unavailable'}`).join('\n\n'):'No physical displays found.';
}
for (const id of ['display','mode','port_a','port_b','custom_a','custom_b','automatic_image']) $(id).addEventListener('change',save);
$('refresh').addEventListener('click',scan);
showSettings(defaults);
window.connectElgatoStreamDeckSocket = (port, uuid, registerEvent, info, actionInfo) => {
  const data=JSON.parse(actionInfo);context=data.context;action=data.action;
  showSettings(data.payload?.settings || {});
  socket=new WebSocket(`ws://127.0.0.1:${port}`);
  socket.onopen=()=>{socket.send(JSON.stringify({event:registerEvent,uuid}));status('Ready.');scan();};
  socket.onmessage=({data})=>{
    const m=JSON.parse(data), p=m.payload||{};
    if(m.event==='didReceiveSettings') showSettings(p.settings||{});
    if(m.event==='sendToPropertyInspector') {
      if(Array.isArray(p.monitors)) showMonitors(p.monitors);
      if(p.status) status(p.status,Boolean(p.error));
      if(Array.isArray(p.monitors)||p.error){clearTimeout(scanTimer);$('refresh').disabled=false;}
    }
  };
  socket.onclose=()=>{clearTimeout(scanTimer);status('Stream Deck disconnected.',true);};
};
