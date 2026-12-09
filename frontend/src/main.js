import { EventsOn, WindowMinimise, WindowToggleMaximise, WindowHide } from '../wailsjs/runtime/runtime';
import { GetState, GetConfig, AddTarget, UpdateTarget, RemoveTarget, RestoreTargets, MoveTarget, MoveChain, SaveView, DeleteView, ExportLog, SetNodeGamma, ClearNodeGamma, GetHostname, GetUI, SaveUI, GetZapret, PickZapretFile, SetZapretAuto, ToggleZapret } from '../wailsjs/go/main/App';

var pcName='ТЫ';
try{GetHostname().then(function(h){if(h)pcName=h;}).catch(function(){});}catch(e){}
const DEF={bad:[255,77,109],warn:[255,179,71],good:[60,232,164]};
const ACCENTS={violet:'#8b7bff',blue:'#4cc9f0',green:'#3ce8a4'};
const PRESETS={nebula:['#8b7bff','#4cc9f0','#3ce8a4'],plasma:['#4cc9f0','#8b7bff','#ff5fd2'],aurora:['#3ce8a4','#a7f3d0','#4cc9f0'],sunset:['#ff4d6d','#ffb347','#ffe066'],acid:['#a3ff12','#3ce8a4','#4cc9f0'],mono:['#8f9bc8','#c3cbee','#eaf0ff']};
const WHO={ok:'ВСЁ ОК',you:pcName,router:'РОУТЕР',isp:'ПРОВАЙДЕР',route:'МАРШРУТ',them:'ОНИ'};
const CHAIN_DEF={you:{x:.04,y:.5},gw:{x:.18,y:.5},isp:{x:.32,y:.5},vpn:{x:.39,y:.5},net:{x:.46,y:.5}};
const G={
 you:{l:[[-6,-6,6,-6],[6,-6,6,6],[6,6,-6,6],[-6,6,-6,-6],[-3,-2,0,1],[0,1,-3,4],[1,4,4,4]]},
 gw:{l:[[0,6,0,-1],[-4,-3,-2,-5],[2,-5,4,-3],[-6,-1,-4,-4],[4,-4,6,-1]],c:[[0,-1,1.4]]},
 isp:{l:[[0,2,0,6],[-2,6,2,6]],p:[[-6,-1,-3,-5,3,-5,6,-1]],c:[[0,1,1.4]]},
 net:{c:[[0,0,1.4]],p:[[0,-6,5,-3,4,3,-2,5,-5,1,-3,-3,1,-3]]},
 google:{c:[[0,0,6]],l:[[-6,0,6,0],[0,-6,0,6],[-4,-4,4,4]]},
 youtube:{p:[[-4,-6,6,0,-4,6,-4,-6]],l:[[8,-4,10,-6],[8,4,10,6]]},
 telegram:{p:[[-7,0,7,-6,2,7,-1,2,-7,0]],l:[[-1,2,7,-6]]},
 steam:{c:[[0,0,6],[0,0,2]],l:[[0,-6,0,-2],[0,2,0,6],[-6,0,-2,0],[2,0,6,0]]},
 github:{c:[[-5,-5,2],[5,-5,2],[0,6,2]],l:[[-5,-3,-5,0],[-5,0,0,4],[5,-3,5,0],[5,0,0,4]]},
 cloudflare:{p:[[-6,0,-3,-5,3,-5,6,0,3,5,-3,5,-6,0]],l:[[0,-5,0,-8],[0,5,0,8],[-6,0,-9,0],[6,0,9,0]]},
 dota:{p:[[-6,6,0,-7,6,6,-6,6]],l:[[0,-7,0,6],[-3,2,3,2]]},
 def:{c:[[0,0,5],[0,0,1.4]]}
};
const dpr=Math.min(devicePixelRatio||1,2);
let state=null,selectedId=null,pos={},chainPos={},views=[],bulk=new Set(),undoStack=null,nodeGamma={},ctxTarget=null;
const viz={density:.6,glow:.65,speed:1,labels:true,grid:false,paused:false,accent:ACCENTS.violet,quality:'high',custom:false,gA:DEF.bad,gB:DEF.warn,gC:DEF.good};
const $=id=>document.getElementById(id);
const hex=h=>[parseInt(h.slice(1,3),16),parseInt(h.slice(3,5),16),parseInt(h.slice(5,7),16)];
const mix=(a,b,t)=>a.map((v,i)=>Math.round(v+(b[i]-v)*t));
const rgb=c=>`rgb(${c[0]},${c[1]},${c[2]})`;
function gradColor(A,B,C,s){return rgb(s>=.5?mix(B,C,(s-.5)/.5):mix(A,B,s/.5));}
function healthColor(s){return viz.custom?gradColor(viz.gA,viz.gB,viz.gC,s):gradColor(DEF.bad,DEF.warn,DEF.good,s);}
function nodeColor(id,s){const g=nodeGamma[id];if(g)return gradColor(hex(g.a),hex(g.b),hex(g.c),s);return healthColor(s);}
function iconSVG(id,color){const g=G[id]||G.def;let s=`<svg viewBox="-10 -10 20 20" width="22" height="22" fill="none" stroke="${color}" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">`;
  (g.l||[]).forEach(a=>s+=`<line x1="${a[0]}" y1="${a[1]}" x2="${a[2]}" y2="${a[3]}"/>`);
  (g.c||[]).forEach(a=>s+=`<circle cx="${a[0]}" cy="${a[1]}" r="${a[2]}"/>`);
  (g.p||[]).forEach(a=>{let p='';for(let i=0;i<a.length;i+=2)p+=`${a[i]},${a[i+1]} `;s+=`<polyline points="${p.trim()}"/>`;});
  return s+'</svg>';}
function drawGlyph(id,x,y,u,color){const g=G[id]||G.def;ctx.save();ctx.translate(x,y);ctx.scale(u,u);ctx.strokeStyle=color;ctx.lineWidth=1.6/u;ctx.lineCap='round';ctx.lineJoin='round';
  (g.l||[]).forEach(a=>{ctx.beginPath();ctx.moveTo(a[0],a[1]);ctx.lineTo(a[2],a[3]);ctx.stroke();});
  (g.c||[]).forEach(a=>{ctx.beginPath();ctx.arc(a[0],a[1],a[2],0,7);ctx.stroke();});
  (g.p||[]).forEach(a=>{ctx.beginPath();ctx.moveTo(a[0],a[1]);for(let i=2;i<a.length;i+=2)ctx.lineTo(a[i],a[i+1]);ctx.stroke();});
  ctx.restore();}

EventsOn('state',s=>{state=s;syncPos();render();updateMax();});
GetConfig().then(c=>{views=c.views||[];nodeGamma=c.nodes||{};chainPos=Object.assign({},CHAIN_DEF,c.chain||{});(c.targets||[]).forEach(t=>pos[t.id]={x:t.x,y:t.y});renderViews();render();});
GetState().then(s=>{if(s&&s.targets){state=s;syncPos();render();updateMax();}});
function syncPos(){if(state)state.targets.forEach(t=>{if(!pos[t.id])pos[t.id]={x:t.x,y:t.y};});}
function updateMax(){}

function bindTog(btn,el){$(btn).onclick=()=>{const e=$(el);e.hidden=!e.hidden;$(btn).setAttribute('aria-pressed',String(!e.hidden));resizeGraph();saveUI();};}
$('tControls').onclick=()=>{const q=$('quickbar'),c=$('controls');const hide=!q.hidden;q.hidden=hide;c.hidden=hide;$('tControls').setAttribute('aria-pressed',String(!hide));resizeGraph();saveUI();};bindTog('tInspector','inspector');
$('tList').onclick=()=>{const e=$('listbar');e.hidden=!e.hidden;$('cards').hidden=e.hidden;$('tList').setAttribute('aria-pressed',String(!e.hidden));resizeGraph();saveUI();};

function applyControls(){viz.glow=+$('cGlow').value/100;viz.density=+$('cDensity').value/100;viz.speed=+$('cSpeed').value/100;viz.labels=$('cLabels').checked;viz.grid=$('cGrid').checked;viz.accent=ACCENTS[$('cAccent').value];viz.quality=$('cQuality').value;viz.custom=$('cCustom').checked;viz.gA=hex($('gA').value);viz.gB=hex($('gB').value);viz.gC=hex($('gC').value);document.documentElement.style.setProperty('--accent',viz.accent);$('gPreview').style.background=`linear-gradient(90deg,${$('gA').value},${$('gB').value},${$('gC').value})`;resizeStars();resizeGraph();render();saveUI();}
['cGlow','cDensity','cSpeed','cLabels','cGrid','cAccent','cQuality','cCustom','gA','gB','gC'].forEach(id=>$(id).addEventListener('input',applyControls));
$('reset').onclick=()=>{$('cGlow').value=65;$('cDensity').value=60;$('cSpeed').value=100;$('cLabels').checked=true;$('cGrid').checked=false;$('cAccent').value='violet';$('cQuality').value='high';$('cCustom').checked=false;$('gA').value='#ff4d6d';$('gB').value='#ffb347';$('gC').value='#3ce8a4';applyControls();};
$('pause').onclick=()=>{viz.paused=!viz.paused;document.body.classList.toggle('paused',viz.paused);$('pause').textContent=viz.paused?'▶':'⏸';saveUI();};
$('export').onclick=async()=>{const p=await ExportLog();toast(p?('Лог: '+p):'Отменено');};
$('randomize').onclick=async()=>{if(!state)return;for(const t of state.targets){const p={x:.35+Math.random()*.6,y:.08+Math.random()*.84};pos[t.id]=p;await MoveTarget(t.id,p.x,p.y);}render();};

let toastTimer=null;
function toast(m,undo){const el=$('toast');$('toastMsg').textContent=m;$('toastUndo').hidden=!undo;el.classList.add('show');clearTimeout(toastTimer);toastTimer=setTimeout(()=>el.classList.remove('show'),undo?6000:3000);}
$('toastUndo').onclick=async()=>{if(undoStack){await RestoreTargets(undoStack);undoStack.forEach(t=>pos[t.id]={x:t.x,y:t.y});undoStack=null;toast('Восстановлено');refreshConfig();}};
async function refreshConfig(){const c=await GetConfig();views=c.views||[];nodeGamma=c.nodes||{};chainPos=Object.assign({},CHAIN_DEF,c.chain||{});renderViews();}
function renderViews(){$('viewSelect').innerHTML=views.map(v=>`<option>${v.name}</option>`).join('');}
$('saveView').onclick=async()=>{const n=$('viewName').value.trim()||('Вид '+(views.length+1));await SaveView(n,JSON.stringify({pos,chainPos,filter:$('filter').value,sort:$('sort').value,search:$('search').value}));await refreshConfig();toast('Вид: '+n);};
$('loadView').onclick=()=>{const v=views.find(x=>x.name===$('viewSelect').value);if(!v)return;const p=JSON.parse(v.payload);pos=p.pos||pos;chainPos=Object.assign({},CHAIN_DEF,p.chainPos||{});$('filter').value=p.filter||'all';$('sort').value=p.sort||'name';$('search').value=p.search||'';render();};
$('delView').onclick=async()=>{const n=$('viewSelect').value;if(!n)return;await DeleteView(n);await refreshConfig();};
$('addBtn').onclick=async()=>{const n=$('addName').value.trim(),h=$('addHost').value.trim();if(!h){toast('Укажи хост');return;}const t=await AddTarget(n,h);if(t&&t.id){pos[t.id]={x:t.x,y:t.y};$('addName').value='';$('addHost').value='';selectedId=t.id;toast('Добавлено');refreshConfig();render();}};
$('saveEdit').onclick=async()=>{if(!selectedId)return;await UpdateTarget(selectedId,$('editName').value.trim(),$('editHost').value.trim());toast('Сохранено');render();};
$('delOne').onclick=async()=>{if(!selectedId)return;const t=state.targets.find(x=>x.id===selectedId);await RemoveTarget(selectedId);undoStack=[t];selectedId=null;toast('Удалено',true);render();};
$('bulkDel').onclick=async()=>{if(!bulk.size)return;const rm=state.targets.filter(t=>bulk.has(t.id));for(const t of rm)await RemoveTarget(t.id);undoStack=rm;bulk.clear();$('selAll').checked=false;toast('Удалено: '+rm.length,true);render();};
$('selAll').onchange=e=>{visible().forEach(t=>e.target.checked?bulk.add(t.id):bulk.delete(t.id));render();};
['search','filter','sort'].forEach(id=>$(id).addEventListener('input',()=>{render();saveUI();}));
function visible(){if(!state)return[];let a=[...state.targets];const q=$('search').value.toLowerCase();if(q)a=a.filter(t=>(t.name+t.host).toLowerCase().includes(q));const f=$('filter').value;if(f!=='all')a=a.filter(t=>t.metrics.level===f);const s=$('sort').value;a.sort((x,y)=>s==='kbps'?y.metrics.kbps-x.metrics.kbps:s==='rtt'?x.metrics.rtt-y.metrics.rtt:s==='score'?x.metrics.score-y.metrics.score:x.name.localeCompare(y.name));return a;}
function select(id,scroll){selectedId=id;render();if(scroll){const c=document.querySelector('.card[data-id="'+id+'"]');if(c)c.scrollIntoView({behavior:'smooth',block:'nearest'});}}

function openCtx(id,x,y){ctxTarget=id;const t=state&&state.targets.find(v=>v.id===id);$('ctxTitle').textContent=(t?t.name:({you:pcName,gw:'РОУТЕР',isp:'ПРОВАЙДЕР',net:'ИНТЕРНЕТ'})[id]||id).toUpperCase();const g=nodeGamma[id]||{a:'#ff4d6d',b:'#ffb347',c:'#3ce8a4'};$('ctxA').value=g.a;$('ctxB').value=g.b;$('ctxC').value=g.c;$('ctxDel').hidden=!t;const m=$('ctx');m.hidden=false;const w=m.offsetWidth,h=m.offsetHeight;m.style.left=Math.min(innerWidth-w-8,Math.max(8,x))+'px';m.style.top=Math.min(innerHeight-h-8,Math.max(8,y))+'px';}
function closeCtx(){$('ctx').hidden=true;ctxTarget=null;}
document.querySelectorAll('.ctx-presets button').forEach(b=>b.onclick=async()=>{if(!ctxTarget)return;const p=PRESETS[b.dataset.g];$('ctxA').value=p[0];$('ctxB').value=p[1];$('ctxC').value=p[2];nodeGamma[ctxTarget]={a:p[0],b:p[1],c:p[2]};await SetNodeGamma(ctxTarget,p[0],p[1],p[2]);render();});
['ctxA','ctxB','ctxC'].forEach(id=>$(id).addEventListener('input',async()=>{if(!ctxTarget)return;const a=$('ctxA').value,b=$('ctxB').value,c=$('ctxC').value;nodeGamma[ctxTarget]={a,b,c};await SetNodeGamma(ctxTarget,a,b,c);render();}));
$('ctxReset').onclick=async()=>{if(!ctxTarget)return;delete nodeGamma[ctxTarget];await ClearNodeGamma(ctxTarget);render();};
$('ctxDel').onclick=async()=>{if(!ctxTarget)return;const t=state.targets.find(v=>v.id===ctxTarget);await RemoveTarget(ctxTarget);undoStack=[t];closeCtx();toast('Удалено',true);render();};
addEventListener('pointerdown',e=>{if(!$('ctx').hidden&&!$('ctx').contains(e.target))closeCtx();if(infoEl&&!infoEl.hidden&&!infoEl.contains(e.target))closeInfo();});
addEventListener('keydown',e=>{if(e.key==='Escape'){closeCtx();closeInfo();}});
addEventListener('resize',()=>{closeCtx();resizeGraph();});

function render(){if(!state)return;const g=$('global');g.textContent=state.global.text;g.className='banner '+state.global.level;
  $('cards').innerHTML=visible().map(t=>{const m=t.metrics;const col=nodeColor(t.id,m.score);const chips=[['RTT',m.rtt+'ms'],['KB/s',m.kbps.toFixed(0)],['LOSS',(m.loss*100).toFixed(0)+'%']].map(c=>`<span class="chip ${m.level}">${c[0]} ${c[1]}</span>`).join('');const h=t.history||[],max=Math.max(...h,1);const pts=h.map((v,i)=>`${(i/Math.max(h.length-1,1))*100},${30-(v/max)*28}`).join(' ');return `<div class="card ${m.level} ${selectedId===t.id?'selected':''}" data-id="${t.id}"><div class="card-head"><input type="checkbox" data-sel="${t.id}" ${bulk.has(t.id)?'checked':''}><div class="avatar ${m.level}">${iconSVG(t.id,col)}</div><div class="meta"><b>${t.name}</b><span class="host">${t.host}</span></div><span class="who ${m.level}">${WHO[t.verdict.who]||''}</span></div><div class="verdict">${t.verdict.text}</div><div class="chips">${chips}</div><svg class="spark" viewBox="0 0 100 32" preserveAspectRatio="none"><polyline points="${pts}" fill="none" stroke="${col}" stroke-width="1.6"/></svg></div>`;}).join('');
  document.querySelectorAll('.card').forEach(c=>{c.onclick=e=>{if(e.target.dataset.sel!==undefined)return;select(c.dataset.id,false);};c.oncontextmenu=e=>{e.preventDefault();openCtx(c.dataset.id,e.clientX,e.clientY);};});
  document.querySelectorAll('[data-sel]').forEach(cb=>cb.onchange=()=>{cb.checked?bulk.add(cb.dataset.sel):bulk.delete(cb.dataset.sel);});
  const t=state.targets.find(x=>x.id===selectedId);$('detailEmpty').hidden=!!t;$('detailBody').hidden=!t;
  if(t){const m=t.metrics;const col=nodeColor(t.id,m.score);$('dAvatar').className='avatar '+m.level;$('dAvatar').innerHTML=iconSVG(t.id,col);$('dName').textContent=t.name;$('dHost').textContent=t.host;$('mKbps').textContent=m.kbps.toFixed(0)+' KB/s';$('mKbps').style.color=col;$('mRtt').textContent=m.rtt+' ms';$('mLoss').textContent=(m.loss*100).toFixed(0)+'%';$('mScore').textContent=(m.score*100).toFixed(0)+'%';const h=t.history||[],max=Math.max(...h,1);const pts=h.map((v,i)=>`${(i/Math.max(h.length-1,1))*100},${38-(v/max)*36}`).join(' '); $('dVerdict').innerHTML=`<svg class="spark big" viewBox="0 0 100 40" preserveAspectRatio="none"><polyline points="${pts}" fill="none" stroke="${col}" stroke-width="1.8"/></svg><div style="margin-top:6px">${t.verdict.text}</div>`;$('editName').value=t.name;$('editHost').value=t.host;}}

const sc=$('stars'),sctx=sc.getContext('2d');const cv=$('graph'),ctx=cv.getContext('2d');let stars=[];
function resizeStars(){const q=viz.quality==='low'?.6:viz.quality==='med'?.85:1;const d=dpr*q;sc.width=innerWidth*d;sc.height=innerHeight*d;sctx.setTransform(d,0,0,d,0,0);const n=viz.quality==='low'?70:viz.quality==='med'?120:170;stars=Array.from({length:n},()=>({x:Math.random()*innerWidth,y:Math.random()*innerHeight,r:Math.random()*1.4+.3,p:Math.random()*6.28,s:.4+Math.random()*1.4}));}
function resizeGraph(){const d=dpr*(viz.quality==='low'?.6:viz.quality==='med'?.85:1);cv.width=cv.clientWidth*d;cv.height=cv.clientHeight*d;ctx.setTransform(d,0,0,d,0,0);}
new ResizeObserver(resizeGraph).observe($('graphwrap'));resizeStars();resizeGraph();

function layout(){const W=cv.clientWidth,H=cv.clientHeight;const map=p=>({x:40+p.x*(W-80),y:30+p.y*(H-70)});const vpn=state&&state.vpn;const active=!!(vpn&&vpn.active);const via=!!(vpn&&vpn.via);const LAB={you:pcName,gw:'РОУТЕР',isp:'ПРОВАЙДЕР',vpn:'VPN',net:'ИНТЕРНЕТ'};const ids=(active&&via)?['you','gw','isp','vpn','net']:['you','gw','isp','net'];const chain=ids.map(id=>Object.assign({id:id,label:LAB[id],r:id==='net'?24:22},map(chainPos[id]||CHAIN_DEF[id]||{x:0.39,y:0.5})));let vpnNode=null;if(active&&!via){vpnNode=Object.assign({id:'vpn',label:'VPN',r:20},map(chainPos['vpn']||{x:0.11,y:0.84}));}const netIdx=chain.length-1;const ts=(state?state.targets:[]).map(t=>{const p=pos[t.id]||{x:t.x,y:t.y};const m=map(p);return {id:t.id,label:t.name,m:t.metrics,x:m.x,y:m.y,r:18};});return {chain,ts,W,H,vpnNode,viaVpn:via,netIdx};}
const bez=(a,b,c,d,t)=>{const u=1-t;return u*u*u*a+3*u*u*t*b+3*u*t*t*c+t*t*t*d;};
const particles={};
function chainCol(id,lvl){if(nodeGamma[id])return nodeColor(id,lvl==='good'?1:lvl==='warn'?.5:0);if(id==='you'||id==='net')return viz.accent;return lvl==='good'?healthColor(1):lvl==='warn'?healthColor(.5):lvl==='bad'?healthColor(0):'rgb(143,155,200)';}
function planet(n,col,icon,ring){const glow=ctx.createRadialGradient(n.x,n.y,0,n.x,n.y,n.r*2.6);glow.addColorStop(0,col.replace('rgb','rgba').replace(')',',.27)'));glow.addColorStop(1,'rgba(0,0,0,0)');ctx.fillStyle=glow;ctx.beginPath();ctx.arc(n.x,n.y,n.r*2.6,0,7);ctx.fill();if(ring){ctx.strokeStyle=col;ctx.globalAlpha=.4;ctx.lineWidth=1;ctx.beginPath();ctx.ellipse(n.x,n.y,n.r*1.7,n.r*.6,-.4,0,7);ctx.stroke();ctx.globalAlpha=1;}if(selectedId===n.id){ctx.strokeStyle=col;ctx.setLineDash([4,4]);ctx.lineWidth=1.4;ctx.beginPath();ctx.arc(n.x,n.y,n.r+7,0,7);ctx.stroke();ctx.setLineDash([]);}const body=ctx.createRadialGradient(n.x-n.r*.4,n.y-n.r*.4,n.r*.2,n.x,n.y,n.r);body.addColorStop(0,'#232c52');body.addColorStop(1,'#0a0f22');ctx.fillStyle=body;ctx.strokeStyle=col;ctx.lineWidth=1.6;ctx.beginPath();ctx.arc(n.x,n.y,n.r,0,7);ctx.fill();ctx.stroke();drawGlyph(icon,n.x,n.y,n.r/9,col);if(viz.labels){ctx.font='10px "Segoe UI",monospace';ctx.textAlign='center';ctx.textBaseline='middle';ctx.fillStyle='#9fb0d8';ctx.fillText(n.label,n.x,n.y+n.r+13);if(n.m){ctx.fillStyle=col;ctx.fillText(n.m.up?(n.m.kbps>0?n.m.kbps.toFixed(0)+' KB/s':'жив'):'ОБРЫВ',n.x,n.y+n.r+26);}}}
function lane(a,b,off,dir,rate,col,size,alpha){const ax=a.x,ay=a.y+off,bx=b.x,by=b.y+off,mx=(ax+bx)/2;ctx.strokeStyle=col;ctx.globalAlpha=.14*alpha;ctx.lineWidth=1;ctx.beginPath();ctx.moveTo(ax,ay);ctx.bezierCurveTo(mx,ay,mx,by,bx,by);ctx.stroke();ctx.globalAlpha=1;const k=a.id+'>'+b.id+(dir>0?':f':':b');const arr=particles[k]||(particles[k]=[]);if(!viz.paused&&Math.random()<viz.density*(.04+rate*.5))arr.push(0);for(let i=arr.length-1;i>=0;i--){if(!viz.paused)arr[i]+=(.003+rate*.012)*viz.speed;if(arr[i]>=1){arr.splice(i,1);continue;}const p=arr[i];const hp=dir>0?p:1-p;const tp=Math.min(1,Math.max(0,hp-0.06*dir));const hx=bez(ax,mx,mx,bx,hp),hy=bez(ay,ay,by,by,hp);const tx=bez(ax,mx,mx,bx,tp),ty=bez(ay,ay,by,by,tp);const tg=ctx.createLinearGradient(tx,ty,hx,hy);tg.addColorStop(0,'rgba(0,0,0,0)');tg.addColorStop(1,col);ctx.strokeStyle=tg;ctx.globalAlpha=alpha;ctx.lineWidth=size*.8;ctx.beginPath();ctx.moveTo(tx,ty);ctx.lineTo(hx,hy);ctx.stroke();ctx.fillStyle=col;ctx.shadowColor=col;ctx.shadowBlur=14*viz.glow;ctx.globalAlpha=alpha;ctx.beginPath();ctx.arc(hx,hy,size,0,7);ctx.fill();ctx.shadowBlur=0;ctx.globalAlpha=1;}}

let drag=null;
function hitNode(x,y){const {chain,ts,vpnNode}=layout();return [...chain,...(vpnNode?[vpnNode]:[]),...ts].find(n=>Math.hypot(n.x-x,n.y-y)<=n.r+6);}
cv.addEventListener('pointerdown',e=>{if(e.button!==0)return;const r=cv.getBoundingClientRect();const x=e.clientX-r.left,y=e.clientY-r.top;const hit=hitNode(x,y);if(hit){drag={id:hit.id,chain:['you','gw','isp','vpn','net'].includes(hit.id),moved:false,sx:x,sy:y};cv.setPointerCapture(e.pointerId);}});
addEventListener('pointermove',e=>{const r=cv.getBoundingClientRect(),x=e.clientX-r.left,y=e.clientY-r.top;if(drag){if(Math.hypot(x-drag.sx,y-drag.sy)>4)drag.moved=true;if(drag.moved){const W=cv.clientWidth,H=cv.clientHeight;const p={x:Math.min(1,Math.max(0,(x-40)/(W-80))),y:Math.min(1,Math.max(0,(y-30)/(H-70)))};if(drag.chain)chainPos[drag.id]=p;else pos[drag.id]=p;}cv.style.cursor='grabbing';return;}cv.style.cursor=hitNode(x,y)?'grab':'default';});
addEventListener('pointerup',async()=>{if(!drag)return;const d=drag;drag=null;cv.style.cursor='default';if(d.moved){const p=d.chain?chainPos[d.id]:pos[d.id];if(d.chain)await MoveChain(d.id,p.x,p.y);else await MoveTarget(d.id,p.x,p.y);}else select(d.id,true);});
cv.addEventListener('contextmenu',e=>{e.preventDefault();const r=cv.getBoundingClientRect();const hit=hitNode(e.clientX-r.left,e.clientY-r.top);if(hit)openCtx(hit.id,e.clientX,e.clientY);else closeCtx();});

function frame(t){sctx.clearRect(0,0,innerWidth,innerHeight);for(const st of stars){sctx.globalAlpha=.25+.75*Math.abs(Math.sin(t/1000*st.s+st.p));sctx.fillStyle='#cfe0ff';sctx.beginPath();sctx.arc(st.x,st.y,st.r,0,7);sctx.fill();}sctx.globalAlpha=1;const {chain,ts,W,H,vpnNode,viaVpn,netIdx}=layout();ctx.clearRect(0,0,W,H);if(viz.grid){ctx.strokeStyle='rgba(122,150,255,.07)';ctx.lineWidth=1;for(let r=60;r<W;r+=70){ctx.beginPath();ctx.arc(chain[3].x,chain[3].y,r,0,7);ctx.stroke();}}const up=state?state.up:false;const gwT=state&&state.chain.gateway.kind==='timeout';const gwL=gwT?(up?'unknown':'bad'):(state&&state.chain.gateway.kind==='unknown'?'unknown':'good');const ispL=state?(state.chain.isp.ok?'good':(up?'warn':'bad')):'unknown';const edges=[];
for(let i=0;i<chain.length-1;i++){edges.push({a:chain[i],b:chain[i+1],src:chain[i].id,lvl:i===0?gwL:(i===1?ispL:'good'),rate:1,outrate:1,chain:true});}
ts.forEach(x=>edges.push({a:chain[netIdx],b:x,src:x.id,lvl:x.m.level,rate:Math.max(.12,Math.min(1,x.m.kbps/200)),outrate:Math.max(.05,1-(x.m.rtt||0)/400),broken:!x.m.up,score:x.m.score}));
if(vpnNode){edges.push({a:chain[0],b:vpnNode,src:'vpn',lvl:'warn',rate:0,outrate:0,chain:true,dashed:true});}edges.forEach(e=>{const col=e.broken?nodeColor(e.src,0):(e.score!==undefined?nodeColor(e.src,e.score):chainCol(e.src,e.lvl));if(e.dashed){const mx=(e.a.x+e.b.x)/2;ctx.strokeStyle=col;ctx.globalAlpha=.55;ctx.lineWidth=1.6;ctx.setLineDash([8,6]);ctx.beginPath();ctx.moveTo(e.a.x,e.a.y);ctx.bezierCurveTo(mx,e.a.y,mx,e.b.y,e.b.x,e.b.y);ctx.stroke();ctx.setLineDash([]);ctx.globalAlpha=1;const lbl=viaVpn?'':'VPN активен, трафик мимо';if(lbl){ctx.fillStyle=col;ctx.font='10px "Segoe UI",monospace';ctx.textAlign='center';ctx.fillText(lbl,(e.a.x+e.b.x)/2,(e.a.y+e.b.y)/2-8);}return;}if(e.broken){const mx=(e.a.x+e.b.x)/2;ctx.strokeStyle=col;ctx.globalAlpha=.5;ctx.lineWidth=1.4;ctx.setLineDash([5,7]);ctx.beginPath();ctx.moveTo(e.a.x,e.a.y);ctx.bezierCurveTo(mx,e.a.y,mx,e.b.y,e.b.x,e.b.y);ctx.stroke();ctx.setLineDash([]);ctx.globalAlpha=1;const bx=bez(e.a.x,mx,mx,e.b.x,.5),by=bez(e.a.y,e.a.y,e.b.y,e.b.y,.5);ctx.strokeStyle=col;ctx.lineWidth=2;ctx.beginPath();ctx.moveTo(bx-5,by-5);ctx.lineTo(bx+5,by+5);ctx.moveTo(bx+5,by-5);ctx.lineTo(bx-5,by+5);ctx.stroke();return;}if(e.chain){lane(e.a,e.b,-4,+1,e.rate,col,2.2,1);lane(e.a,e.b,+4,-1,e.outrate,col,1.6,.7);}else{lane(e.a,e.b,+4,+1,e.rate,col,2.4,1);lane(e.a,e.b,-4,-1,e.outrate,col,1.6,.7);}});chain.forEach(n=>{const lvl=n.id==='gw'?gwL:(n.id==='isp'||n.id==='net')?ispL:'good';const shake=(drag&&drag.moved&&drag.id===n.id)?{x:Math.sin(Date.now()*0.03)*2.5,y:Math.cos(Date.now()*0.04)*2.5}:{x:0,y:0};planet({id:n.id,label:n.label,r:n.r,x:n.x+shake.x,y:n.y+shake.y},chainCol(n.id,lvl),n.id,n.id==='isp'||n.id==='net');});
if(vpnNode){const shake2=(drag&&drag.moved&&drag.id==='vpn')?{x:Math.sin(Date.now()*0.03)*2.5,y:Math.cos(Date.now()*0.04)*2.5}:{x:0,y:0};planet({id:vpnNode.id,label:vpnNode.label,r:vpnNode.r,x:vpnNode.x+shake2.x,y:vpnNode.y+shake2.y},chainCol('vpn','good'),'vpn',false);}
const netNode=chain.find(n=>n.id==='net');
if(netNode&&state&&state.max_kbps>0){ctx.save();ctx.font='bold 11px "Segoe UI",monospace';ctx.textAlign='center';ctx.textBaseline='bottom';ctx.shadowColor='rgba(0,0,0,.7)';ctx.shadowBlur=4;ctx.fillStyle='rgba(234,240,255,.95)';ctx.fillText('MAX '+(state.max_kbps/1024).toFixed(2)+' MB/s',netNode.x,netNode.y-netNode.r-6);ctx.restore();}ts.forEach(n=>planet(n,nodeColor(n.id,n.m.score),n.id,false));requestAnimationFrame(frame);}
requestAnimationFrame(frame);
var saveTimer=null, uiLoaded=false;
function saveUI(){
  if(!uiLoaded) return;
  clearTimeout(saveTimer);
  saveTimer=setTimeout(function(){
    var u={
      controls:{glow:$('cGlow').value,density:$('cDensity').value,speed:$('cSpeed').value,labels:$('cLabels').checked,grid:$('cGrid').checked,accent:$('cAccent').value,quality:$('cQuality').value,custom:$('cCustom').checked,gA:$('gA').value,gB:$('gB').value,gC:$('gC').value},
      panels:{controls:!$('controls').hidden,quick:!$('quickbar').hidden,list:!$('listbar').hidden,inspector:!$('inspector').hidden},
      list:{filter:$('filter').value,sort:$('sort').value,search:$('search').value},
      paused:viz.paused
    };
    SaveUI(JSON.stringify(u)).catch(function(){});
  },600);
}
function loadUI(){
  GetUI().then(function(s){
    try{
      if(s){
        var u=JSON.parse(s), c=u.controls||{};
        if(c.glow!=null)$('cGlow').value=c.glow;
        if(c.density!=null)$('cDensity').value=c.density;
        if(c.speed!=null)$('cSpeed').value=c.speed;
        if(c.labels!=null)$('cLabels').checked=!!c.labels;
        if(c.grid!=null)$('cGrid').checked=!!c.grid;
        if(c.accent)$('cAccent').value=c.accent;
        if(c.quality)$('cQuality').value=c.quality;
        if(c.custom!=null)$('cCustom').checked=!!c.custom;
        if(c.gA)$('gA').value=c.gA;
        if(c.gB)$('gB').value=c.gB;
        if(c.gC)$('gC').value=c.gC;
        if(u.list){$('filter').value=u.list.filter||'all';$('sort').value=u.list.sort||'name';$('search').value=u.list.search||'';}
        if(u.panels){
          $('controls').hidden=!u.panels.controls;$('tControls').setAttribute('aria-pressed',String(!!u.panels.controls));
          $('listbar').hidden=!u.panels.list;$('cards').hidden=!u.panels.list;$('tList').setAttribute('aria-pressed',String(!!u.panels.list));
          $('inspector').hidden=!u.panels.inspector;$('tInspector').setAttribute('aria-pressed',String(!!u.panels.inspector));
          if(u.panels.quick!=null){$('quickbar').hidden=!u.panels.quick;$('controls').hidden=!u.panels.quick;$('tControls').setAttribute('aria-pressed',String(!!u.panels.quick));}
        }
        if(u.paused){viz.paused=true;document.body.classList.add('paused');$('pause').textContent='▶';}
      }
    }catch(e){}
    uiLoaded=true;
    applyControls();
  }).catch(function(){uiLoaded=true;});
}
applyControls();
loadUI();
const wMin=document.getElementById('wMin'),wMax=document.getElementById('wMax'),wClose=document.getElementById('wClose');
if(wMin)wMin.onclick=()=>WindowMinimise();
if(wMax)wMax.onclick=()=>WindowToggleMaximise();
if(wClose)wClose.onclick=()=>WindowHide();
const hdr=document.querySelector('header');
if(hdr)hdr.addEventListener('dblclick',e=>{if(e.target.closest('button,input,select'))return;WindowToggleMaximise();});

GetHostname().then(n => { if (n) pcName = n; }).catch(() => {});
let infoEl=null, infoTimer=null;
function closeInfo(){ if(infoEl)infoEl.hidden=true; clearTimeout(infoTimer); }
function openInfo(id,x,y){
  if(!infoEl){
    infoEl=document.createElement('div');
    infoEl.id='info';
    document.body.appendChild(infoEl);
    infoEl.addEventListener('pointerdown',e=>e.stopPropagation());
  }
  let html='<button class="info-close">×</button>';
  const t=state&&state.targets.find(v=>v.id===id);
  if(t){
    const m=t.metrics, col=nodeColor(id,m.score);
    const st=s=>`<span class="chip ${s.ok?'good':(s.kind==='skip'?'':'bad')}">${s.kind}${s.ms?' '+s.ms+'ms':''}</span>`;
    html+=`<div class="info-head"><b style="color:${col}">${t.name}</b><span class="host">${t.host}</span></div>
      <div class="info-grid">
        <div><span>RTT</span><b>${m.rtt} ms</b></div>
        <div><span>Скорость</span><b>${m.kbps.toFixed(0)} KB/s</b></div>
        <div><span>Потери</span><b>${(m.loss*100).toFixed(0)}%</b></div>
        <div><span>Индекс</span><b>${(m.score*100).toFixed(0)}%</b></div>
      </div>
      <div class="info-stages">DNS ${st(t.probe.dns)} TCP ${st(t.probe.tcp)} TLS ${st(t.probe.tls)} HTTP ${st(t.probe.http)}</div>
      <div class="info-verdict ${m.level}">${t.verdict.text}</div>`;
  } else {
    const names={you:pcName,gw:'Роутер',isp:'Провайдер',vpn:'VPN',net:'Интернет'};
    let extra='Узел цепочки.';
    if(state){
      if(id==='gw')extra='Шлюз: '+state.chain.gateway.kind+' '+(state.chain.gateway.detail||'');
      if(id==='isp')extra='ISP: '+state.chain.isp.kind+' '+state.chain.isp.ms+'ms '+(state.chain.isp.detail||'');
      if(id==='net')extra='Выход в интернет: '+(state.up?'жив':'лежит');
    }
    html+=`<div class="info-head"><b>${names[id]||id}</b></div><div class="info-verdict">${extra}</div>`;
  }
  infoEl.innerHTML=html;
  infoEl.hidden=false;
  const w=infoEl.offsetWidth,h=infoEl.offsetHeight;
  infoEl.style.left=Math.min(innerWidth-w-10,Math.max(10,x))+'px';
  infoEl.style.top=Math.min(innerHeight-h-10,Math.max(10,y))+'px';
  clearTimeout(infoTimer);
  infoTimer=setTimeout(closeInfo,12000);
  infoEl.querySelector('.info-close').onclick=closeInfo;
}
cv.addEventListener('dblclick',e=>{
  const r=cv.getBoundingClientRect();
  const hit=hitNode(e.clientX-r.left,e.clientY-r.top);
  if(hit)openInfo(hit.id,e.clientX,e.clientY);else closeInfo();
});
const zapBtn=$('zapretBtn');
async function refreshZapret(){
  try{
    const s=await GetZapret();
    zapBtn.classList.toggle('on',s.running);
    zapBtn.classList.toggle('auto',s.auto);
    zapBtn.textContent=s.path?(s.running?'🛡 Zapret: ВКЛ':'🛡 Zapret: выкл'):'🛡 Zapret: выбрать файл';
    zapBtn.title=(s.path?('Файл: '+s.path):'Файл не выбран')+' · ЛКМ: старт/стоп · ПКМ: автостарт';
  }catch(e){}
}
zapBtn.onclick=async()=>{
  let s=await GetZapret();
  if(!s.path){const p=await PickZapretFile();if(!p){return;}}
  await ToggleZapret();
  refreshZapret();
};
zapBtn.oncontextmenu=async(e)=>{e.preventDefault();const s=await GetZapret();await SetZapretAuto(!s.auto);refreshZapret();};
refreshZapret();
$('tControls').onclick=()=>{const q=$('quickbar'),c=$('controls');const hide=!q.hidden;q.hidden=hide;c.hidden=hide;$('tControls').setAttribute('aria-pressed',String(!hide));resizeGraph();saveUI();};