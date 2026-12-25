package main

const page = `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8">
<title>寄存器设备调试平台</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:"Microsoft YaHei UI","Segoe UI",sans-serif;background:#f7f8fc;color:#1c2430}
.top{background:#5b3df0;color:#fff;padding:22px 28px;display:flex;justify-content:center;align-items:center;position:relative}
.top b{font-size:28px;letter-spacing:2px}.top span{font-size:13px;letter-spacing:1px;position:absolute;right:28px}
.wrap{display:flex;min-height:calc(100vh - 58px)}
.side{width:240px;background:#fff;border-right:1px solid #e4e7f0;padding:14px 10px}
.side div{padding:11px 14px;border-radius:6px;color:#344054;cursor:pointer}.side .act{background:#efebff;color:#5b3df0;font-weight:700}
.main{flex:1;padding:32px 44px;max-width:1280px}
h1{margin:0;font-size:36px}.crumb{color:#5b3df0;font-size:13px;margin:2px 0 14px}
.panel{background:#fff;border:1px solid #e4e7f0;padding:24px 26px;margin-bottom:18px;border-radius:10px}
.cfg{display:grid;grid-template-columns:1.4fr 1.2fr .7fr .7fr;gap:12px 16px}
.cfg label{font-size:13px;color:#475467;display:grid;gap:5px}
input,select{padding:8px;border:1px solid #cbd2dc;border-radius:4px;font-size:15px;width:100%}
.blue{background:#175cd3;color:#fff;border:0;padding:10px 16px;font-weight:700;cursor:pointer}
.grey{background:#eaecf0;border:0;padding:10px 16px;font-weight:700;cursor:pointer}
.statusbar{padding:8px 2px;font-size:15px}.stale{color:#b54708;font-weight:700;display:none}
.yellow{background:#fff8e6;border:1px solid #f5e3b3;padding:14px 18px;margin-bottom:14px;border-radius:8px}
.yellow .t{color:#8a6d1a;font-size:14px}.big{font-size:26px;font-weight:800;color:#7a5a00;margin:4px 0}
.note{color:#5c4a12}.mono{font-family:Consolas,monospace;color:#667085;font-size:14px;margin-top:6px}
.row{display:flex;gap:14px;align-items:center;flex-wrap:wrap;margin:10px 0}
.row select,.row input{width:auto}
label.safe{display:flex;gap:8px;align-items:center;margin:12px 0;cursor:pointer}
label.safe input{width:18px;height:18px}
.btns{display:flex;gap:18px;align-items:center;margin:8px 0}
button.act{border:0;color:#fff;padding:18px 48px;font-size:20px;font-weight:700;cursor:pointer;border-radius:4px}
button.act:disabled{background:#d0d5dd;cursor:not-allowed}
.up{background:#027a48}.down{background:#c4320a}
.small{color:#667085;font-size:14px}
details{margin-top:10px}summary{cursor:pointer;font-weight:600}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(96px,1fr));gap:8px;margin-top:8px;font-size:14px}
.io{border:1px solid #e4e7f0;padding:7px;text-align:center;background:#fff}
.on{color:#027a48;font-weight:700}.off{color:#98a2b3}
pre{background:#101828;color:#d0d5dd;padding:12px;max-height:200px;overflow:auto;font-size:13px;white-space:pre-wrap}
</style></head><body>
<div class="top"><b>A&nbsp;&nbsp;寄存器设备调试平台</b><span>MODBUS TCP</span></div>
<div class="wrap">
<nav class="side">
<div class="act" data-t="sec-door">▣ 自动门状态</div>
<div data-t="sec-io">▦ I/O 点位</div>
<div data-t="sec-door">⇄ Modbus TCP 操作</div>
<div data-t="sec-log">≡ 通信日志</div>
<div data-t="sec-cfg">⚙ 说明与配置</div></nav>
<div class="main">
<h1>自动门状态</h1><div class="crumb">首页 › 设备管理 › 自动门状态</div>
<section class="panel" id="sec-cfg"><div class="cfg">
<label>设备类型 / 连接模式<select><option>真实设备 · 自动门（AW-RM203）</option></select></label>
<label>设备 IP / 主机名<input id="host"></label>
<label>TCP 端口<input id="port" type="number"></label>
<label>Unit ID<input id="unit" type="number"></label>
<label>TCP 超时（秒）<input id="timeoutSec" type="number"></label>
<label>状态刷新（毫秒）<input id="pollMs" type="number"></label>
<button class="blue" onclick="refresh()">测试设备连通性（只读）</button>
<button class="grey" onclick="saveCfg()">保存配置</button>
</div></section>
<div class="statusbar"><span id="conn">● 未读取</span>
<label style="margin-left:18px;cursor:pointer"><input type="checkbox" id="auto"> 开启自动刷新</label>
<span class="small">未开启时不读取，状态为空白；无响应 10 秒自动停止</span></div>
<div class="stale" id="stale">⚠ 数据已过期，请检查通信</div>
<section class="yellow" id="sec-door"><div class="t">实时门体状态</div>
<div class="big" id="state"></div><div class="note" id="note"></div>
<div class="mono" id="raw"></div></section>
<div class="row"><span>关门到位输入点（按实际接线选择）：</span>
<select id="closeInput"><option value="0">未配置</option></select>
<span>触发脉冲：</span><input id="pulseMs" type="number" style="width:80px"><span>毫秒</span></div>
<div class="row" id="ioSummary"></div>
<label class="safe"><input type="checkbox" id="safe">真实设备操作前，我已确认门口及运行轨道无人、无障碍物</label>
<div class="btns"><button class="act up" id="up" disabled>▲ 上升</button>
<button class="act down" id="down" disabled>▼ 下降</button>
<button class="grey" onclick="refresh()">只读刷新状态</button><span class="small" id="testMsg"></span></div>
<div class="small">Y01 / 线圈 1：上升 · Y02 / 线圈 2：下降 · 寄存器 7 的 bit0–bit7：X01–X08 · 未配置关门限位时无法确认关门到位。</div>
<details id="sec-io"><summary>▶ I/O 实时信号（8 路输入 · 2 路输出）</summary><div class="grid" id="ios"></div></details>
<details id="sec-log"><summary>▶ 通信日志</summary><pre id="logs"></pre></details>
</div></div>
<script>
const $=id=>document.getElementById(id);
for(let i=1;i<=8;i++){let o=document.createElement('option');o.value=i;o.textContent='X0'+i;$('closeInput').appendChild(o)}
let lastOk=Date.now(),cfgLoaded=false;
$('safe').onchange=e=>{$('up').disabled=$('down').disabled=!e.target.checked};
async function cmd(c){
 if(c==='down'&&!confirm('确认下降关门？请再次确认轨道无人。'))return;
 $('up').disabled=$('down').disabled=true;
 let r=await(await fetch('/api/cmd',{method:'POST',body:JSON.stringify({cmd:c})})).json();
 if(!r.ok)alert('指令失败：'+r.error);
 $('safe').checked=false;refresh();
}
$('up').onclick=()=>cmd('up');$('down').onclick=()=>cmd('down');
async function saveCfg(){
 let c={host:$('host').value,port:+$('port').value,unit:+$('unit').value,timeoutSec:+$('timeoutSec').value,pollMs:+$('pollMs').value,pulseMs:+$('pulseMs').value,closeInput:+$('closeInput').value};
 await fetch('/api/config',{method:'POST',body:JSON.stringify(c)});$('testMsg').textContent='配置已保存';refresh();
}
async function refresh(){
 try{
  let s=await(await fetch('/api/status')).json();
  if(!cfgLoaded){for(let k of['host','port','unit','timeoutSec','pollMs','pulseMs','closeInput'])$(k).value=s.cfg[k];cfgLoaded=true}
  $('conn').textContent=s.ok?('● 设备通信  TCP 可达；Modbus 读取正常，Unit ID '+s.cfg.unit+'    最近读取：'+s.time+'    读取耗时 '+s.elapsedMs+' ms'):('● 设备通信异常：'+s.error);
  $('testMsg').textContent=s.ok?'只读连通性测试成功':'';
  if(s.ok){lastOk=Date.now();failSince=0}else if(timer){if(!failSince)failSince=Date.now();if(Date.now()-failSince>10000){$('auto').checked=false;setAuto(false);$('conn').textContent='● 无响应已自动停止刷新'}}
  $('state').textContent=s.doorState;$('note').textContent=s.doorNote;
  $('raw').textContent='X01 上升到位：'+(s.inputs[0]?'已到位':'未到位')+'    FC01 输出：0x'+s.coils.toString(16).padStart(2,'0')+'  |  FC03 寄存器 7：0x'+s.reg7.toString(16).padStart(4,'0');
  $('ioSummary').innerHTML='<span><b>Y01 上升输出：</b>'+(s.outputs[0]?'通 (ON)':'断 (OFF)')+'</span><span><b>Y02 下降输出：</b>'+(s.outputs[1]?'通 (ON)':'断 (OFF)')+'</span>';
  let h='';
  s.inputs.forEach((v,i)=>{h+='<div class="io"><b>X0'+(i+1)+'</b><br><span class="'+(v?'on':'off')+'">'+(v?'● 有信号':'○ 无信号')+'</span></div>'});
  s.outputs.forEach((v,i)=>{h+='<div class="io"><b>Y0'+(i+1)+'</b><br><span class="'+(v?'on':'off')+'">'+(v?'● 输出':'○ 断开')+'</span></div>'});
  $('ios').innerHTML=h;$('logs').textContent=(s.logs||[]).join('\n');
 }catch(e){$('conn').textContent='● 上位机服务无响应'}
 $('stale').style.display=(Date.now()-lastOk>5000)?'block':'none';
}
document.querySelectorAll('.side div').forEach(d=>d.onclick=()=>{
 document.querySelectorAll('.side div').forEach(x=>x.classList.remove('act'));d.classList.add('act');
 let t=document.getElementById(d.dataset.t);if(t){if(t.tagName==='DETAILS')t.open=true;t.scrollIntoView({behavior:'smooth',block:'start'})}});
let timer=null,failSince=0;
function setAuto(on){
 if(timer){clearInterval(timer);timer=null}
 if(on){failSince=0;refresh();timer=setInterval(refresh,1000)}
 else{$('conn').textContent='● 未读取';$('state').textContent='';$('note').textContent='';$('raw').textContent='';$('ioSummary').innerHTML='';$('ios').innerHTML='';$('testMsg').textContent=''}
}
$('auto').onchange=e=>setAuto(e.target.checked);
</script></body></html>`
