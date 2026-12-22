/* ---------- helpers shared by the newer pages ---------- */
const art=(app,kind)=>`/api/art?app=${app}&kind=${kind}${REMOTE&&kind!=='cover'?`&w=${kind==='logo'?600:1200}`:''}`;
const bg=(app,kind)=>`background-image:url('${art(app,kind)}'),linear-gradient(160deg,var(--c,#5a5360),color-mix(in srgb,var(--c,#5a5360) 40%,#000))`;
const ico=(n,c)=>`<svg class="ic${c?' '+c:''}" aria-hidden="true"><use href="#i-${n}"/></svg>`;
const cap=s=>s.charAt(0).toUpperCase()+s.slice(1);
const dkey=s=>{const [y,m,d]=s.split('-').map(Number);return new Date(y,m-1,d)};
const addD=(d,n)=>new Date(d.getFullYear(),d.getMonth(),d.getDate()+n);
const pct=(a,b)=>b?Math.round(a/b*100):0;
const LS={get(k,d){try{return localStorage.getItem('gl-'+k)??d}catch(e){return d}},set(k,v){try{localStorage.setItem('gl-'+k,v)}catch(e){}}};
const gOf=app=>G[app]||{id:app,name:'App '+app,color:'#8a838c',play:{hours:0,sessions:0,last:0},installed:false,profile:{},stats:null};
// only touches the page when something changed, so hover effects and open menus survive a refresh
function put(sel,h){const e=typeof sel==='string'?$(sel):sel;if(!e||e._h===h)return false;const was=moveSnap(e);e._h=h;e.innerHTML=h;movePlay(e,was);return true}
// one <img> that steps aside for the game's name when there is no picture
const pic=(app,kind,cls,alt)=>`<img class="${cls||''}" src="${art(app,kind)}" alt="${esc(alt||'')}" loading="lazy" decoding="async" draggable="false">`;
document.addEventListener('error',e=>{const i=e.target;if(i.tagName==='IMG'){i.hidden=true;i.parentElement?.classList.add('noart')}},true);
const dayMins=(list)=>{const o={};for(const s of list)for(const [k,m] of splitByDay(s))o[k]=(o[k]||0)+m;return o};

/* a rectangle cut diagonally into one piece per game: parts=[{app,w}], slant in % of the width */
function slices(parts,kind,slant){
 const sum=parts.reduce((a,p)=>a+p.w,0)||1,min=parts.length>3?.12:.24;
 let ws=parts.map(p=>Math.max(min,p.w/sum));const t0=ws.reduce((a,b)=>a+b,0);ws=ws.map(w=>w/t0*100);
 let x=0;return parts.map((p,i)=>{
  const a=x,b=x+ws[i];x=b;const L=i?a-slant/2:0,R=i<parts.length-1?b+slant/2:100,w=R-L,q=v=>(v/w*100).toFixed(2)+'%';
  return `<i${kind==='hero'?` data-foc="${p.app}"`:''} style="--c:${gOf(p.app).color};left:${L.toFixed(2)}%;width:${w.toFixed(2)}%;clip-path:polygon(${i?`calc(${q(slant)} + 1px)`:'0'} 0,${i<parts.length-1?`calc(100% - 1px)`:'100%'} 0,${i<parts.length-1?`calc(${q(w-slant)} - 1px)`:'100%'} 100%,${i?'1px':'0'} 100%);${bg(p.app,kind)}"></i>`}).join('')}

/* column chart: rows=[{k,label,v,tip,sel,data}], one hue, value on hover */
function columns(id,rows,o={}){
 const max=Math.max(...rows.map(r=>r.v),o.min||0)||1,step=niceStep(max),top=Math.ceil(max/step)*step,best=rows.reduce((a,r,i)=>r.v>rows[a].v?i:a,0);
 const grid=[];for(let v=step;v<=top+1e-9;v+=step)grid.push(v);
 return `<div class="cols${rows.length>20?' dense':''}" id="${id}" style="--n:${rows.length}${o.h?`;--h:${o.h}px`:''}"><div class="cgrid" aria-hidden="true">${grid.map(v=>`<span style="bottom:${v/top*100}%"><em>${fmtH(v)}${o.unit||''}</em></span>`).join('')}</div>
 <div class="cbars">${rows.map((r,i)=>`<button type="button" class="cb${r.sel?' on':''}${r.dim?' dim':''}" ${r.data||''} data-tip="${esc(r.tip||'')}" aria-label="${esc(r.label+': '+fmtH(r.v)+(o.unit||''))}">${i===best&&r.v>0?`<b>${fmtH(r.v)}</b>`:''}<i style="height:${r.v>0?Math.max(1.5,r.v/top*100).toFixed(2):0}%"></i></button>`).join('')}</div>
 <div class="clab" aria-hidden="true">${rows.map(r=>`<span>${r.lab??esc(r.label)}</span>`).join('')}</div></div>`}
function niceStep(max){const r=max/3,p=10**Math.floor(Math.log10(r||1));return [1,2,2.5,5,10].map(x=>x*p).find(x=>x>=r)||p}

/* one tooltip for every chart: data-tip holds ready-made HTML */
const TIP=document.createElement('div');TIP.id='tip';TIP.hidden=true;document.body.append(TIP);
function tipShow(el,x,y){const h=el.dataset.tip;if(!h){TIP.hidden=true;return}if(TIP._h!==h){TIP._h=h;TIP.innerHTML=h}TIP.hidden=false;
 const w=TIP.offsetWidth,hh=TIP.offsetHeight;TIP.style.left=Math.max(8,Math.min(innerWidth-w-8,x-w/2))+'px';TIP.style.top=(y-hh-14<8?y+18:y-hh-14)+'px'}
document.addEventListener('pointermove',e=>{const el=e.target.closest?.('[data-tip]');if(el)tipShow(el,e.clientX,e.clientY);else TIP.hidden=true},{passive:true});
document.addEventListener('focusin',e=>{const el=e.target.closest?.('[data-tip]');if(el&&el.matches(':focus-visible')){const r=el.getBoundingClientRect();tipShow(el,r.left+r.width/2,r.top)}else TIP.hidden=true});
document.addEventListener('scroll',()=>{TIP.hidden=true},{passive:true,capture:true});
/* the games of a day, week or month: cover, name, time */
const tipList=(title,items,more)=>`<h4>${title}</h4>${items.map(([app,v])=>`<div class="tr tg"><span class="thumb" style="--c:${gOf(app).color}"><img src="${art(app,'cover').split('&w=')[0]}&w=120" alt=""></span><span>${esc(gOf(app).name)}</span><b>${v}</b></div>`).join('')}${more?`<div class="muted small">${more}</div>`:''}`;

/* "?" beside a title: how that part works, in words and a small moving picture; hover to peek, click to keep open */
const HANIM={
 rows:'<g><rect x="10" y="12" width="96" height="11" rx="3" class="h1"/><rect x="10" y="31" width="68" height="11" rx="3"/><rect x="10" y="50" width="44" height="11" rx="3"/></g><g class="pp"><rect x="92" y="28" width="78" height="42" rx="6" class="pb"/><path d="M100 40h40M100 49h52M100 58h30" class="ln"/></g><path d="M0 0v13l3.4-3 2.6 5.5 2.7-1.3-2.6-5.3 4.5-.3z" class="cur"><animateMotion dur="3s" repeatCount="indefinite" keyTimes="0;.35;.8;1" keyPoints="0;1;1;0" calcMode="linear" path="M150 78L88 18"/></path>',
 cols:'<g><rect x="14" y="44" width="16" height="28" rx="2"/><rect x="36" y="30" width="16" height="42" rx="2"/><rect x="58" y="16" width="16" height="56" rx="2" class="h1"/><rect x="80" y="36" width="16" height="36" rx="2"/><rect x="102" y="52" width="16" height="20" rx="2"/></g><g class="pp"><rect x="104" y="6" width="68" height="28" rx="6" class="pb"/><path d="M112 16h30M112 24h48" class="ln"/></g><path d="M0 0v13l3.4-3 2.6 5.5 2.7-1.3-2.6-5.3 4.5-.3z" class="cur"><animateMotion dur="3s" repeatCount="indefinite" keyTimes="0;.35;.8;1" keyPoints="0;1;1;0" calcMode="linear" path="M160 80L66 34"/></path>',
 tile:'<rect x="22" y="8" width="44" height="66" rx="6"/><g class="pp"><rect x="22" y="8" width="44" height="66" rx="6" class="h2"/><rect x="28" y="58" width="32" height="10" rx="4" class="pb"/></g><rect x="78" y="8" width="44" height="66" rx="6"/><rect x="134" y="8" width="44" height="66" rx="6"/><path d="M0 0v13l3.4-3 2.6 5.5 2.7-1.3-2.6-5.3 4.5-.3z" class="cur"><animateMotion dur="3s" repeatCount="indefinite" keyTimes="0;.35;.8;1" keyPoints="0;1;1;0" calcMode="linear" path="M150 80L46 60"/></path>',
 click:'<rect x="14" y="14" width="40" height="54" rx="6" class="h1"/><rect x="62" y="14" width="40" height="54" rx="6"/><g class="pp"><path d="M116 22h56M116 34h44M116 46h52M116 58h36" class="ln t"/></g><path d="M0 0v13l3.4-3 2.6 5.5 2.7-1.3-2.6-5.3 4.5-.3z" class="cur"><animateMotion dur="3s" repeatCount="indefinite" keyTimes="0;.35;.8;1" keyPoints="0;1;1;0" calcMode="linear" path="M150 78L34 44"/></path><circle cx="34" cy="44" r="4" class="ping"/>'};
const help=(txt,an='')=>`<button type="button" class="qm" data-help="${esc(txt)}" data-an="${an}" aria-label="${t('Hướng dẫn')}">?</button>`;
const HPOP=document.createElement('div');HPOP.id='hpop';HPOP.hidden=true;HPOP.setAttribute('role','tooltip');document.body.append(HPOP);
function hpopShow(b,pin){if(HPOP._b!==b||HPOP.hidden){const a=HANIM[b.dataset.an];HPOP.innerHTML=`${a?`<svg viewBox="0 0 190 88" aria-hidden="true">${a}</svg>`:''}<p>${esc(b.dataset.help)}</p>`;HPOP.hidden=false;HPOP._b=b;HPOP._p=false;
  const r=b.getBoundingClientRect(),w=HPOP.offsetWidth,h=HPOP.offsetHeight;HPOP.style.left=Math.max(8,Math.min(innerWidth-w-8,r.left+r.width/2-w/2))+'px';HPOP.style.top=(r.bottom+h+10>innerHeight?r.top-h-8:r.bottom+8)+'px'}
 if(pin)HPOP._p=true}
function hpopHide(force){if(force||!HPOP._p){HPOP.hidden=true;HPOP._p=false;HPOP._b=null}}
document.addEventListener('pointerover',e=>{const b=e.target.closest?.('.qm');if(b&&e.pointerType!=='touch')hpopShow(b);else if(!HPOP.hidden&&!e.target.closest?.('#hpop'))hpopHide()});
document.addEventListener('focusin',e=>{const b=e.target.closest?.('.qm');if(b&&b.matches(':focus-visible'))hpopShow(b)});
document.addEventListener('focusout',e=>{if(e.target.closest?.('.qm'))hpopHide()});
document.addEventListener('click',e=>{const b=e.target.closest?.('.qm');if(b){e.preventDefault();if(HPOP._b===b&&HPOP._p)hpopHide(true);else hpopShow(b,true)}else if(!e.target.closest?.('#hpop'))hpopHide(true)});
document.addEventListener('keydown',e=>{if(e.key==='Escape')hpopHide(true)});
addEventListener('scroll',()=>hpopHide(true),{passive:true});

/* small menu next to a "⋯" button: items=[label, function, icon] */
function openMenu(btn,items){
 closeMenu();const m=document.createElement('div');m.className='menu';m.id='menu';m.setAttribute('role','menu');
 for(const [label,fn,ic,cls] of items){const b=document.createElement('button');b.type='button';b.setAttribute('role','menuitem');b.className=cls||'';b.innerHTML=ico(ic)+`<span>${esc(label)}</span>`;b.onclick=ev=>{ev.stopPropagation();closeMenu();fn()};m.append(b)}
 document.body.append(m);const r=btn.getBoundingClientRect(),w=m.offsetWidth,h=m.offsetHeight;
 m.style.left=Math.max(8,Math.min(innerWidth-w-8,r.right-w))+'px';m.style.top=(r.bottom+h+8>innerHeight?Math.max(8,r.top-h-6):r.bottom+6)+'px';m.querySelector('button')?.focus();openMenu.btn=btn}
function closeMenu(){$('#menu')?.remove()}
document.addEventListener('pointerdown',e=>{if($('#menu')&&!e.target.closest('#menu'))closeMenu()});
document.addEventListener('keydown',e=>{if(e.key==='Escape'&&$('#menu')){closeMenu();openMenu.btn?.focus()}});
addEventListener('scroll',closeMenu,{passive:true});

/* ---------- finished games ---------- */
const isFin=app=>!!S.finished?.[app];
const finishes=app=>S.finishes?.[app]||(isFin(app)?[S.finished[app]]:[]); // every time, oldest first
const endAch=g=>(g.stats?.achievements||[]).filter(a=>a.cat==='ket'&&a.mine).sort((a,b)=>a.mineAt-b.mineAt)[0];
const finGuess=()=>S.games.filter(g=>g.play.hours>=2&&!isFin(g.id)&&!S.finishSkip?.[g.id]&&endAch(g));
async function setFinished(app,on,at){const j=await api(`/api/finished?app=${app}&on=${on?1:0}${at?'&at='+at:''}`);if(j){if(on){toast(t('Đã chuyển {0} vào Đã phá đảo',gOf(app).name));}await load()}}
function gameMenu(btn,app){
 const it=[];
 if(isFin(app))it.push(...(view==='game'&&gsub==='ke'&&matchMedia('(hover:hover)').matches?[]:[[t('Phá đảo lần {0}',finishes(app).length+1),()=>doneDialog(app),'flag']]),[t('Sửa ngày phá đảo'),()=>finEdit(app),'cal'],[t('Bỏ đánh dấu phá đảo'),()=>setFinished(app,false),'x']);
 else it.push([t('Đã phá đảo'),()=>doneDialog(app),'flag']);
 it.push([t('Dùng làm theme'),()=>setTheme('game:'+app),'brush']);
 if((S.restore||[]).some(r=>r.app===app))it.push([t('Xem các bản save'),()=>{rapp=app;setView('khoiphuc')},'restore']);
 openMenu(btn,it)}
/* "finished?" with the moment GameLog found: the last save, or the end of the last session */
const dtIn=x=>{const d=new Date(x*1000);return `${key(d)}T${pad(d.getHours())}:${pad(d.getMinutes())}`};
async function doneDialog(app){
 const g=gOf(app),old=finishes(app),n=old.length+1;let r={at:nowS(),from:'now'};
 try{r=await (await fetch(`/api/finish-time?app=${app}${demo?'&demo=1':''}`)).json()}catch(e){}
 const why={save:t('lần lưu game gần nhất'),play:t('lần chơi gần nhất trong app'),now:t('bây giờ')}[r.from]||'';
 $('#dlgbody').innerHTML=`<div class="dfin"><span class="thumb" style="--c:${g.color}">${pic(app,'cover')}</span><div><h2>${n>1?t('Phá đảo {0} lần {1}?',esc(g.name),n):t('Bạn đã phá đảo {0}?',esc(g.name))}</h2>
  <p class="dwhen"><b>${fmtDT(r.at)}</b><span class="muted">${why}</span></p><label class="small muted">${t('Đổi thời điểm')} <input type="datetime-local" id="fat" value="${dtIn(r.at)}" max="${dtIn(nowS())}"></label>
  ${old.length?`<ul class="dold">${old.map((x,i)=>`<li>${ico('flag')}${t('Lần {0}',i+1)}: ${fmtDT(x)}</li>`).join('')}</ul>`:''}<p class="small muted">${n>1?t('Các lần phá đảo trước vẫn được giữ.'):t('Chơi tiếp sau này cũng không làm đổi ngày này.')}</p></div></div>
  <div class="row" style="justify-content:flex-end"><button class="btn" id="fcancel">${t('Hủy')}</button><button class="btn pri" id="fok">${ico('flag')}${t('Đã phá đảo')}</button></div>`;
 const dlg=$('#dlg');if(!dlg.open)dlg.showModal();$('#fok').focus();$('#fcancel').onclick=()=>dlg.close();
 $('#fok').onclick=async()=>{const v=$('#fat').value,at=v===dtIn(r.at)?r.at:Math.floor(new Date(v).getTime()/1000)||r.at;dlg.close();
  if(n===1)return setFinished(app,true,at);if(await api(`/api/finished?app=${app}&again=1&at=${at}`)){toast(t('Đã ghi {0} phá đảo lần {1}',g.name,n));load()}}}
function finEdit(app){
 const old=finishes(app),dlg=$('#dlg');
 $('#dlgbody').innerHTML=`<h2 style="font-size:28px">${esc(gOf(app).name)}</h2><div class="fedit">${old.map((x,i)=>`<label><span>${t('Lần {0}',i+1)}</span><input type="datetime-local" data-from="${x}" value="${dtIn(x)}" max="${dtIn(nowS())}"><button type="button" class="btn sm" data-del aria-label="${t('Xóa')}">${ico('x')}</button></label>`).join('')}</div><div class="row" style="justify-content:flex-end"><button class="btn" id="fcancel">${t('Hủy')}</button><button class="btn pri" id="fok">${t('Lưu')}</button></div>`;
 dlg.showModal();$('#fcancel').onclick=()=>dlg.close();const gone=[];
 for(const b of dlg.querySelectorAll('[data-del]'))b.onclick=()=>{gone.push(+b.previousElementSibling.dataset.from);b.parentElement.remove()};
 $('#fok').onclick=async()=>{const ch=[...dlg.querySelectorAll('[data-from]')].filter(i=>i.value&&i.value!==dtIn(+i.dataset.from)).map(i=>[+i.dataset.from,Math.floor(new Date(i.value).getTime()/1000)]);dlg.close();
  for(const f of gone)await api(`/api/finished?app=${app}&from=${f}&at=0`);for(const [f,a] of ch)await api(`/api/finished?app=${app}&from=${f}&at=${a}`);load()}}
/* any game ever played can go to the finished shelf */
function finPicker(){
 const all=S.games.filter(g=>!isFin(g.id)&&g.play.hours>0).sort((a,b)=>b.play.last-a.play.last),dlg=$('#dlg');
 $('#dlgbody').innerHTML=`<div class="row" style="justify-content:space-between;flex-wrap:nowrap"><h2 style="font-size:28px">${t('Thêm game đã phá đảo')}</h2><button class="btn sm" id="fcancel">${t('Đóng')}</button></div><input type="search" id="fpq" placeholder="${t('Tìm trong {0} game',all.length)}" style="width:100%;margin:10px 0 14px"><div class="fpick" id="fpick"></div>`;
 const draw=()=>{const q=$('#fpq').value.trim().toLowerCase();put('#fpick',all.filter(g=>!q||g.name.toLowerCase().includes(q)).map(g=>`<button type="button" data-done="${g.id}"><span class="thumb" style="--c:${g.color}">${pic(g.id,'cover')}</span><b>${esc(g.name)}</b><small>${fmtH(g.play.hours)}h · ${lastPlayed(g)}</small></button>`).join('')||`<p class="muted">${t('Không có game nào khớp.')}</p>`)};
 draw();dlg.classList.add('wide');dlg.showModal();$('#fpq').oninput=draw;$('#fcancel').onclick=()=>dlg.close()}

/* names of bosses, endings and story steps you have not reached stay covered until the game is finished */
const SPOIL=new Set(['boss','ket','cottruyen']);
const spoils=(app,a)=>!a.mine&&SPOIL.has(a.cat)&&!S.config?.showSpoilers&&!isFin(app);

/* ---------- calendar ---------- */
function monthData(){
 const p=`${month.getFullYear()}-${pad(month.getMonth()+1)}`,byDay={};
 for(const s of sessions())for(const [k,mn] of splitByDay(s)){if(!k.startsWith(p))continue;(byDay[k]=byDay[k]||{});byDay[k][s.app]=(byDay[k][s.app]||0)+mn}
 return byDay}
function renderCal(){
 const byDay=monthData(),y=month.getFullYear(),m=month.getMonth();
 const lead=(new Date(y,m,1).getDay()+6)%7,dim=new Date(y,m+1,0).getDate(),today=key(new Date()),liveApps=new Set((S.live||[]).map(l=>l.app));
 let h=[...Array(7)].map((_,i)=>`<div class="wd">${esc(new Date(2024,0,1+i).toLocaleDateString(LOC(),{weekday:'short'}))}</div>`).join('');
 for(let i=0;i<lead;i++)h+='<div class="d out"></div>';
 for(let d=1;d<=dim;d++){
  const k=`${y}-${pad(m+1)}-${pad(d)}`,day=Object.entries(byDay[k]||{}).sort((a,b)=>b[1]-a[1]),tot=day.reduce((a,b)=>a+b[1],0),fut=k>today;
  const ev=evOfDay(k),boss=ev.filter(e=>e.kind==='boss').length,ach=ev.filter(e=>e.kind!=='boss').length;
  const mk=boss?`<span class="mk boss">${ico('boss')}${boss}</span>`:ach?`<span class="mk">${ico('ach')}${ach}</span>`:'';
  const live=k===today&&day.some(x=>liveApps.has(x[0])),shown=day.slice(0,3);
  const tip=day.length?tipList(`${d}/${m+1} · ${fmtM(tot)}`,day.slice(0,8).map(x=>[x[0],fmtM(x[1])]),day.length>8?t('+{0} game khác',day.length-8):''):'';
  h+=`<button class="d${day.length?' has':''}${k===today?' today':''}${k===sel?' sel':''}${live?' live':''}" data-k="${k}"${fut?' disabled':''} data-tip="${esc(tip)}" aria-label="${d}: ${tot?fmtM(tot)+', '+esc(day.map(x=>gOf(x[0]).name).join(', ')):'-'}">${day.length?`<span class="pics">${slices(shown.map(x=>({app:x[0],w:x[1]})),'cover',26)}</span>`:''}<span class="n">${d}</span>${tot?`<span class="h">${fmtC(tot)}</span>`:''}${mk}${day.length>3?`<span class="more">+${day.length-3}</span>`:''}</button>`}
 for(let i=0;i<(7-(lead+dim)%7)%7;i++)h+='<div class="d out"></div>';
 const mk=y*12+m,cal=$('#cal');if(put(cal,h)&&cal._mk!==undefined&&cal._mk!==mk&&moveOK())cal.animate([{opacity:.1,transform:`translateX(${mk>cal._mk?34:-34}px)`},{opacity:1,transform:'none'}],{duration:380,easing:EASE});cal._mk=mk}

let barMode=LS.get('bars','day');
function renderBars(){
 const now=new Date(),list=sessions(),dm=dayMins(list),per={};
 for(const s of list)for(const [k,mn] of splitByDay(s)){(per[k]=per[k]||{});per[k][s.app]=(per[k][s.app]||0)+mn}
 const merge=ks=>{const o={};for(const k of ks)for(const [a,m] of Object.entries(per[k]||{}))o[a]=(o[a]||0)+m;return Object.entries(o).sort((a,b)=>b[1]-a[1])};
 const tip=(title,ks)=>{const g=merge(ks),tot=g.reduce((a,b)=>a+b[1],0);return tot?tipList(`${title} · ${fmtM(tot)}`,g.slice(0,6).map(x=>[x[0],fmtM(x[1])]),g.length>6?t('+{0} game khác',g.length-6):''):`<h4>${title}</h4><div class="muted small">${t('Không chơi')}</div>`};
 let rows=[],y=month.getFullYear(),m=month.getMonth(),title='';
 if(barMode==='day'){title=cap(month.toLocaleDateString(LOC(),{month:'long',year:'numeric'}));
  for(let d=1;d<=new Date(y,m+1,0).getDate();d++){const dt=new Date(y,m,d),k=key(dt);rows.push({label:dt.toLocaleDateString(LOC(),{weekday:'long',day:'numeric',month:'numeric'}),lab:d,v:(dm[k]||0)/60,tip:tip(cap(dt.toLocaleDateString(LOC(),{weekday:'long',day:'numeric',month:'numeric'})),[k]),sel:k===sel,data:`data-k="${k}"${dt>now?' disabled':''}`})}}
 else if(barMode==='week'){const last=new Date(y,m+1,0)>now?now:new Date(y,m+1,0);let mon=addD(last,-((last.getDay()+6)%7));title=t('16 tuần tới {0}',fmtD(last.getTime()/1000));
  for(let i=15;i>=0;i--){const a=addD(mon,-7*i),ks=[...Array(7)].map((_,j)=>key(addD(a,j))),lb=`${a.getDate()}/${a.getMonth()+1}`;rows.push({label:t('Tuần từ {0}',lb),lab:lb,v:ks.reduce((q,k)=>q+(dm[k]||0),0)/60,tip:tip(t('Tuần từ {0}',lb),ks),sel:sel&&ks.includes(sel),data:`data-mgo="${key(a)}"`})}}
 else{title=t('Năm {0}',y);for(let i=0;i<12;i++){const p=`${y}-${pad(i+1)}`,ks=Object.keys(dm).filter(k=>k.startsWith(p)),nm=cap(new Date(y,i,1).toLocaleDateString(LOC(),{month:'long'}));rows.push({label:nm,lab:new Date(y,i,1).toLocaleDateString(LOC(),{month:LANG==='vi'?'numeric':'short'}).replace(/^/,LANG==='vi'?'T':''),v:ks.reduce((q,k)=>q+dm[k],0)/60,tip:tip(nm,ks),sel:i===m,data:`data-mgo="${p}-01"`})}}
 const tot=rows.reduce((a,r)=>a+r.v,0),n=rows.filter(r=>r.v>0).length;
 put('#bars',`<div class="bhead"><div><h3>${t('Giờ chơi')}</h3><span class="muted small">${esc(title)} · ${t('{0} giờ',fmtH(tot))}${n?` · ${t({day:'trung bình {0} mỗi ngày có chơi',week:'trung bình {0} mỗi tuần có chơi',month:'trung bình {0} mỗi tháng có chơi'}[barMode],fmtM(tot/n*60))}`:''}</span></div><div class="seg" role="group" aria-label="${t('Giờ chơi')}">${[['day','Ngày'],['week','Tuần'],['month','Tháng']].map(([k,l])=>`<button type="button" data-bars="${k}" aria-pressed="${barMode===k}">${t(l)}</button>`).join('')}</div></div>${columns('hcols',rows,{unit:'h'})}`)}

/* the day panel: three ways to show the sessions, picked with the buttons on top */
const SESSTYLES=[['a','Cắt chéo','s-cut'],['b','Thẻ lớn','s-card'],['c','Dòng thời gian','s-line']];
let sesStyle=LS.get('ses','a');
function renderDay(){
 const el=$('#day');
 if(!sel){put(el,`<p class="empty">${t('Chọn một ngày trên lịch.')}</p>`);return}
 const dt=dkey(sel),ss=sessions().filter(s=>splitByDay(s).some(x=>x[0]===sel)).sort((a,b)=>a.start-b.start),ev=evOfDay(sel);
 const tot=ss.reduce((a,s)=>a+(splitByDay(s).find(x=>x[0]===sel)||[0,0])[1],0);
 const title=dt.toLocaleDateString(LOC(),{weekday:'long',day:'numeric',month:'long'});
 let h=`<div class="dhead"><div><h2>${esc(cap(title))}</h2><div class="daytot">${ss.length?`<b>${fmtM(tot)}</b>`:`<span class="muted">${t('Không chơi ngày này')}</span>`}</div></div>${ss.length?`<div class="seg icons" role="group" aria-label="${t('Kiểu hiển thị phiên chơi')}">${SESSTYLES.map(([k,l,i])=>`<button type="button" data-ses="${k}" aria-pressed="${sesStyle===k}" title="${t(l)}" aria-label="${t(l)}">${ico(i)}</button>`).join('')}</div>`:''}</div>`;
 // each event goes to the one session of its game it is closest to (inside, or up to 10 min before / 30 min after)
 const owner=new Map();
 for(const e of ev){let best=null,bd=Infinity;
  for(const s of ss){if(s.app!==e.app)continue;const end=s.live?nowS():s.end;if(e.at<s.start-600||e.at>end+1800)continue;
   const d=e.at<s.start?s.start-e.at:e.at>end?e.at-end:0;if(d<bd){bd=d;best=s}}
  if(best)owner.set(e,best)}
 const used=new Set();
 const rows=ss.map(s=>{const g=gOf(s.app),sev=ev.filter(e=>owner.get(e)===s);sev.forEach(e=>used.add(e));
  const ad=achDelta(g,s),sd=statDeltaText(g,s),run=s.live||s.paused;
  return {s,g,run,time:`${fmtT(s.start)}–${run?'…':fmtT(s.end)}`,dur:`${run?`${t('đang chơi')}${s.paused?' · AFK':''} · `:''}${fmtM(sessMin(s))}`,
   ex:`${s.abrupt?`<div class="kv"><span>${t('dừng đột ngột')}</span></div>`:''}${ad?`<div class="kv"><span>${esc(ad)}</span></div>`:''}${sd?`<div class="kv"><span>${t('Chỉ số trong phiên: ')}${sd}</span></div>`:''}${sev.length?`<ul class="ev">${sev.map(evLine).join('')}</ul>`:''}`}});
 const nm=r=>`<button type="button" class="gname" data-g="${r.s.app}">${esc(r.g.name)}</button>`;
 if(rows.length&&sesStyle==='a')
  h+=`<div class="sesA">${rows.map(r=>`<div class="sa${r.run?' run':''}"><button type="button" class="cut" data-g="${r.s.app}" tabindex="-1" aria-hidden="true" style="--c:${r.g.color};${bg(r.s.app,'hero')}"></button><div class="stx"><div class="tm">${r.time}</div>${nm(r)}<div class="dur">${r.dur}</div>${r.ex}</div></div>`).join('')}</div>`;
 else if(rows.length&&sesStyle==='b')
  h+=`<div class="sesB">${rows.map(r=>`<article class="sb${r.run?' run':''}" style="--c:${r.g.color}"><button type="button" class="hero" data-g="${r.s.app}" style="${bg(r.s.app,'hero')}" aria-label="${esc(r.g.name)}"><span class="lg">${pic(r.s.app,'logo','',r.g.name)}<b>${esc(r.g.name)}</b></span><span class="wh"><span class="tm">${r.time}</span><span class="dur">${r.dur}</span></span></button>${r.ex?`<div class="sx">${r.ex}</div>`:''}</article>`).join('')}</div>`;
 else if(rows.length){
  const d0=dt.getTime()/1000,W=x=>Math.max(0,Math.min(100,(x-d0)/864));
  h+=`<div class="day24" aria-hidden="true"><div class="trk">${rows.map(r=>{const a=W(r.s.start),b=W(r.s.live?nowS():r.s.end);return `<i style="--c:${r.g.color};left:${a}%;width:${Math.max(.6,b-a)}%;${bg(r.s.app,'cover')}" data-tip="${esc(`<h4>${esc(r.g.name)}</h4>${r.time} · ${r.dur}`)}"></i>`}).join('')}</div><div class="hrs">${[0,6,12,18,24].map(x=>`<span style="left:${x/24*100}%">${x}h</span>`).join('')}</div></div>`;
  h+=`<div class="sesC">${rows.map((r,i)=>{const p=rows[i-1],gap=p&&!p.run?(r.s.start-p.s.end)/60:0;return `${gap>=20?`<div class="gap">${t('nghỉ {0}',fmtM(gap))}</div>`:''}<div class="sc${r.run?' run':''}" style="--c:${r.g.color}"><div class="when"><b>${fmtT(r.s.start)}</b><span>${r.run?'…':fmtT(r.s.end)}</span></div><button type="button" class="thumb" data-g="${r.s.app}" tabindex="-1" aria-hidden="true">${pic(r.s.app,'cover')}</button><div class="stx">${nm(r)}<div class="dur">${r.dur}</div>${r.ex}</div></div>`}).join('')}</div>`}
 const orphan=ev.filter(e=>!used.has(e));
 if(orphan.length)h+=`<ul class="ev orphan">${orphan.map(evLine).join('')}</ul>`;
 put(el,h)}

/* ---------- by game: the shelf ---------- */
const PLAYING_DAYS=14;
let sq='',gsub='ke'; // the two pages of this tab: ke = the shelf, ds = one game with the list beside it
/* the light under a cover takes the strongest colour of the cover itself */
const GLOW=(()=>{try{return JSON.parse(LS.get('glow','{}'))}catch(e){return {}}})();
const glow=app=>GLOW[app]?`;--glow:${GLOW[app]}`:'';
function vivid(im,w,h){
 const cv=document.createElement('canvas');cv.width=w;cv.height=h;const x=cv.getContext('2d',{willReadFrequently:true});x.drawImage(im,0,0,w,h);
 const d=x.getImageData(0,0,w,h).data,H=new Array(24).fill(0),Q=new Array(24).fill(0),L=new Array(24).fill(0),C=new Array(24).fill(0);
 for(let i=0;i<d.length;i+=4){const r=d[i]/255,g=d[i+1]/255,b=d[i+2]/255,mx=Math.max(r,g,b),mn=Math.min(r,g,b),c=mx-mn;if(c<.14||mx<.2)continue;
  let q=mx===r?((g-b)/c+6)%6:mx===g?(b-r)/c+2:(r-g)/c+4;q*=60;const k=Math.floor(q/15)%24,v=c*c;H[k]+=v;Q[k]+=q*v;L[k]+=(mx+mn)/2*v;C[k]+=v}
 const k=H.indexOf(Math.max(...H));return H[k]>.4?[Q[k]/H[k],80,Math.round(Math.max(52,Math.min(66,L[k]/C[k]*100+10)))]:null}
document.addEventListener('load',e=>{const i=e.target;if(i.tagName!=='IMG'||!i.classList.contains('cov'))return;const el=i.closest('.tile'),app=el?.querySelector('[data-g]')?.dataset.g;if(!app||GLOW[app])return;
 try{const c=vivid(i,24,36);GLOW[app]=c?`hsl(${c[0].toFixed(0)} ${c[1]}% ${c[2]}%)`:'#cfd3da';LS.set('glow',JSON.stringify(GLOW));el.style.setProperty('--glow',GLOW[app])}catch(e){}},true);
const lastPlayed=g=>{const d=Math.floor((dkey(key(new Date()))-dkey(key(new Date(g.play.last*1000))))/864e5+.5);return d<=0?t('hôm nay'):d===1?t('hôm qua'):d<14?t('{0} ngày trước',d):fmtD(g.play.last)};
function renderShelf(){
 const since=nowS()-PLAYING_DAYS*86400,L=new Set((S.live||[]).map(l=>l.app));
 const mins={},days={},d14=[...Array(14)].map((_,i)=>key(addD(new Date(),i-13)));
 for(const s of S.sessions){if((s.live?nowS():s.end)<since)continue;for(const [k,m] of splitByDay(s)){(days[s.app]=days[s.app]||{});days[s.app][k]=(days[s.app][k]||0)+m;if(d14.includes(k))mins[s.app]=(mins[s.app]||0)+m}}
 const now=S.games.filter(g=>g.play.last>=since&&(!isFin(g.id)||L.has(g.id))).sort((a,b)=>(L.has(b.id)-L.has(a.id))||b.play.last-a.play.last);
 const fin=S.games.filter(g=>isFin(g.id)).sort((a,b)=>finishes(b.id).at(-1)-finishes(a.id).at(-1)),guess=finGuess();
 const bars=g=>{const v=d14.map(k=>days[g.id]?.[k]||0),mx=Math.max(...v,1);return `<span class="mini" aria-hidden="true">${v.map(x=>`<i style="height:${x?Math.max(8,x/mx*100):0}%"></i>`).join('')}</span>`};
 let h=`<div class="shead"><h2>${t('Đang chơi')}<small>${now.length}</small>${help(t('Game có chơi trong {0} ngày gần nhất. Rê chuột lên một game để xem chi tiết và nút Đã phá đảo.',PLAYING_DAYS),'tile')}</h2><div class="find"><input type="search" id="sq" value="${esc(sq)}" placeholder="${t('Tìm trong {0} game',S.games.length)}" aria-label="${t('Tìm game')}" autocomplete="off"><div id="sres" class="sres" hidden></div></div></div>`;
 h+=now.length?`<div class="shelf">${now.map(g=>{const st=g.stats;return `<div class="tile play" data-tilt style="--c:${g.color}${glow(g.id)}"><button type="button" class="tb1" data-g="${g.id}" aria-label="${esc(g.name)}">${pic(g.id,'cover','cov')}<span class="nm0">${esc(g.name)}</span><span class="shine"></span>
  <span class="tinfo"><b class="nm">${esc(g.name)}</b><span class="big">${fmtH(g.play.hours)}<em>${t('giờ')}</em></span><span class="ln">${L.has(g.id)?`<span class="lv">${t('Đang chơi')}</span>`:lastPlayed(g)}</span>
   <span class="more1"><span class="kvx"><span>${t('14 ngày qua')}</span><b>${fmtM(mins[g.id]||0)}</b></span>${bars(g)}<span class="kvx"><span>${t('Số lần chơi')}</span><b>${g.play.sessions}</b></span><span class="kvx"><span>${t('Mỗi lần')}</span><b>${fmtM(g.play.avgMin||0)}</b></span>${st?.total?`<span class="kvx"><span>${t('Achievement')}</span><b>${st.mine}/${st.total}</b></span>`:''}</span></span></button><button type="button" class="tdone" data-done="${g.id}">${ico('flag')}${t('Đã phá đảo')}</button><button type="button" class="dots" data-gmenu="${g.id}" aria-label="${t('Thêm')}">⋯</button></div>`}).join('')}</div>`:`<p class="empty">${t('Chưa chơi game nào trong {0} ngày qua.',PLAYING_DAYS)}</p>`;
 h+=`<div class="shead"><h2>${t('Đã phá đảo')}<small>${fin.length}</small></h2><button type="button" class="btn sm" data-finadd>+ ${t('Thêm game đã phá đảo')}</button></div>`;
 if(guess.length)h+=`<div class="guess"><p>${t('Bạn đã mở achievement kết thúc của {0} game này. Đưa vào Đã phá đảo?',guess.length)}</p><div class="glist2">${guess.slice(0,12).map(g=>`<div class="gs"><button type="button" class="thumb" data-g="${g.id}">${pic(g.id,'cover','',g.name)}</button><span><b>${esc(g.name)}</b><small>${fmtD(endAch(g).mineAt)}</small></span><button type="button" class="btn sm pri" data-fin="${g.id}" data-at="${endAch(g).mineAt}">${t('Đúng')}</button><button type="button" class="btn sm" data-finskip="${g.id}">${t('Chưa')}</button></div>`).join('')}</div>${guess.length>1?`<button type="button" class="btn sm" data-finall>${t('Đưa cả {0} game vào',guess.length)}</button>`:''}</div>`;
 h+=fin.length?`<div class="shelf done">${fin.map(g=>{const fs=finishes(g.id);return `<div class="tile" data-tilt style="--c:${g.color}${glow(g.id)}">${fs.length>1?`<span class="xn" title="${esc(fs.map((x,i)=>t('Lần {0}',i+1)+': '+fmtD(x)).join(', '))}">×${fs.length}</span>`:''}<button type="button" class="tb1" data-g="${g.id}" aria-label="${esc(g.name)}">${pic(g.id,'cover','cov')}<span class="nm0">${esc(g.name)}</span><span class="shine"></span><span class="tinfo"><b class="nm">${esc(g.name)}</b><span class="ln">${ico('flag')}${fmtD(fs.at(-1))}</span><span class="more1">${fs.length>1?fs.slice(0,-1).map((x,i)=>`<span class="kvx"><span>${t('Lần {0}',i+1)}</span><b>${fmtD(x)}</b></span>`).join(''):''}<span class="kvx"><span>${t('Giờ chơi')}</span><b>${fmtH(g.play.hours)}h</b></span><span class="kvx"><span>${t('Số lần chơi')}</span><b>${g.play.sessions}</b></span></span></span></button><button type="button" class="tdone" data-done="${g.id}">${ico('flag')}${t('Phá đảo lần {0}',fs.length+1)}</button><button type="button" class="dots" data-gmenu="${g.id}" aria-label="${t('Thêm')}">⋯</button></div>`}).join('')}</div>`
  :guess.length?'':`<p class="empty">${t('Game bạn đánh dấu đã phá đảo sẽ nằm ở đây.')}</p>`;
 const keep=document.activeElement?.id==='sq';
 if(put('#gshelf',h)&&keep){const i=$('#sq');i.focus();i.setSelectionRange(i.value.length,i.value.length)}
 if(keep)renderFind()}
function renderFind(){
 const box=$('#sres');if(!box)return;const q=sq.trim().toLowerCase();
 const gs=S.games.filter(g=>!q||g.name.toLowerCase().includes(q)||(g.genre||'').toLowerCase().includes(q)).sort((a,b)=>b.play.last-a.play.last||b.play.hours-a.play.hours);
 put(box,gs.slice(0,60).map(g=>`<button type="button" data-g="${g.id}"><span class="thumb">${pic(g.id,'cover')}</span><span>${esc(g.name)}<small>${g.play.last?`${fmtH(g.play.hours)} ${t('giờ')} · ${lastPlayed(g)}`:t('chưa chơi')}</small></span></button>`).join('')||`<p class="muted small">${t('Không có game nào khớp.')}</p>`);box.hidden=false}
document.addEventListener('focusin',e=>{if(e.target.id==='sq')renderFind();else if(!e.target.closest?.('.find')&&$('#sres'))$('#sres').hidden=true});
document.addEventListener('pointerdown',e=>{if(!e.target.closest?.('.find')&&$('#sres'))$('#sres').hidden=true});

/* covers lean towards the pointer; a light runs over them */
document.addEventListener('pointermove',e=>{
 const c=e.pointerType==='touch'?null:e.target.closest?.('[data-tilt]');
 if(document._tilt&&document._tilt!==c){const o=document._tilt;o.style.removeProperty('--rx');o.style.removeProperty('--ry');o.classList.remove('tilt')}
 document._tilt=c;if(!c)return;const r=c.getBoundingClientRect(),x=(e.clientX-r.left)/r.width,y=(e.clientY-r.top)/r.height;
 c.classList.add('tilt');c.style.setProperty('--ry',((x-.5)*16).toFixed(1)+'deg');c.style.setProperty('--rx',((.5-y)*12).toFixed(1)+'deg');c.style.setProperty('--mx',(x*100).toFixed(0)+'%');c.style.setProperty('--my',(y*100).toFixed(0)+'%')},{passive:true});

function renderGameList(){
 const gs=gamesSorted();
 const val=g=>gsort==='sessions'?g.play.sessions:gsort==='month'?fmtH(g.play.monthHours||0)+' '+t('giờ'):gsort==='ach'?`${g.stats?.mine||0}/${g.stats?.total||0}`:gsort==='last'?(g.play.last?fmtD(g.play.last):''):fmtH(g.play.hours)+' '+t('giờ');
 const keep=document.activeElement?.id==='gq',top=$('#glist').scrollTop;
 if(put('#glist',`<input id="gq" type="search" placeholder="${t('Tìm game')}" value="${esc(gq)}" aria-label="${t('Tìm game')}"><div class="gtools">${sortSelect('gsort')}<div class="row"><button class="btn sm" data-f="inst" aria-pressed="${gfilter==='inst'}">${t('Đã cài')}</button><button class="btn sm" data-f="all" aria-pressed="${gfilter==='all'}">${t('Cả game đã gỡ')}</button></div></div>`+
  gs.map(g=>`<button class="gi" data-g="${g.id}" aria-current="${g.id===gid}"><span class="thumb" style="--c:${g.color}">${pic(g.id,'cover')}</span><span>${esc(g.name)}</span><small>${g.play.live?t('đang chơi'):esc(val(g))}</small></button>`).join(''))){$('#glist').scrollTop=top;if(keep){const i=$('#gq');i.focus();i.setSelectionRange(i.value.length,i.value.length)}}
 const opts=gs.map(g=>`<option value="${g.id}"${g.id===gid?' selected':''}>${esc(g.name)} (${fmtH(g.play.hours)} ${t('giờ')})</option>`).join('');
 put('.gmobile',`<select id="gsel" aria-label="${t('Game')}">${opts}</select>`)}

let logN=8;
function gameTop(g){
 const p=g.play;
 return `<div class="ghero" style="--c:${g.color}"><div class="gbg" style="${bg(g.id,'hero')}"></div><button type="button" class="dots" data-gmenu="${g.id}" aria-label="${t('Thêm')}">⋯</button>
  <div class="glogo">${pic(g.id,'logo','',g.name)}<h2>${esc(g.name)}</h2></div>
  <div class="row chips">${isFin(g.id)?`<span class="chip fin">${ico('flag')}${finishes(g.id).length>1?t('Phá đảo {0} lần, gần nhất {1}',finishes(g.id).length,fmtD(finishes(g.id).at(-1))):t('Phá đảo {0}',fmtD(S.finished[g.id]))}</span>`:''}${p.live?`<span class="chip live">${t('Đang chơi')}</span>`:''}${g.genre?`<span class="chip">${esc(g.genre)}</span>`:''}${!g.installed?`<span class="chip">${t('Đã gỡ')}</span>`:''}</div></div>`}
function gameLog(g){
 const ss=S.sessions.filter(s=>s.app===g.id).sort((a,b)=>b.start-a.start);if(!ss.length)return '';
 const dm=dayMins(ss),now=new Date(),rows=[];
 for(let i=11;i>=0;i--){const d=new Date(now.getFullYear(),now.getMonth()-i,1),pf=`${d.getFullYear()}-${pad(d.getMonth()+1)}`,v=Object.entries(dm).filter(([k])=>k.startsWith(pf)).reduce((a,[,m])=>a+m,0)/60,nm=cap(d.toLocaleDateString(LOC(),{month:'long',year:'numeric'}));
  rows.push({label:nm,lab:`${d.getMonth()+1}/${String(d.getFullYear()).slice(2)}`,v,tip:`<h4>${esc(nm)}</h4>${v?fmtM(v*60):t('Không chơi')}`,data:`data-mgo="${pf}-01"`})}
 const evs=S.events.filter(e=>e.mine&&e.app===g.id),seen=new Set(),out=[];let mo='';
 for(const s of ss.slice(0,logN)){const d=new Date(s.start*1000),mk=cap(d.toLocaleDateString(LOC(),{month:'long',year:'numeric'}));
  if(mk!==mo){mo=mk;out.push(`<li class="mo">${esc(mk)}</li>`)}
  const end=s.live?nowS():s.end,sev=evs.filter(e=>!seen.has(e)&&e.at>=s.start-600&&e.at<=end+1800);sev.forEach(e=>seen.add(e));const sd=statDeltaText(g,s);
  out.push(`<li><button type="button" class="dl" data-day="${key(d)}"><b>${d.getDate()}</b><small>${esc(d.toLocaleDateString(LOC(),{weekday:'short'}))}</small></button><div><span class="tm">${fmtT(s.start)}–${s.live||s.paused?'…':fmtT(s.end)}</span><b class="dur">${fmtM(sessMin(s))}</b>${s.abrupt?` <span class="src">${t('dừng đột ngột')}</span>`:''}${s.account?`<span class="src">${esc(acctName(s.account))}</span>`:''}${sd?`<div class="kv"><span>${sd}</span></div>`:''}${sev.length?`<ul class="ev">${sev.map(evLine).join('')}</ul>`:''}</div></li>`)}
 return fold('log',t('Nhật ký chơi'),`<b>${ss.length}</b> ${t('phiên')} · ${fmtH(g.play.hours)}h`,`${columns('gcols',rows,{unit:'h',h:92})}<ul class="plog">${out.join('')}</ul>${ss.length>logN?`<button type="button" class="btn sm" data-logmore>${t('Xem thêm {0} phiên',Math.min(30,ss.length-logN))}</button>`:''}`)}

/* ---------- navigation ---------- */
const VIEWS=['lich','game','nam','hoso','lol','covua','khoiphuc','caidat'];
let lastTab='lich';
const tabBox=v=>{const b=document.querySelector(`.tabs button[data-v="${v}"]`);return b?.offsetWidth?{l:b.offsetLeft,t:b.offsetTop,w:b.offsetWidth,h:b.offsetHeight}:null};
function setView(v){
 if(!VIEWS.includes(v))v='lich';
 const was=view,old=tabBox(was),fresh=$('#v-'+v).hidden;
 view=v;if(v!=='caidat')lastTab=v;$('#gear').setAttribute('aria-pressed',v==='caidat');
 for(const b of document.querySelectorAll('.tabs button'))b.setAttribute('aria-selected',b.dataset.v===v);
 for(const x of VIEWS)$('#v-'+x).hidden=v!==x;
 const hs=v==='game'&&gid&&gsub==='ds'?`#game-${gid}`:'#'+v;if(location.hash!==hs)history.replaceState(null,'',hs);
 document.body.dataset.view=v;render();
 if(S&&fresh){enter($('#v-'+v),VIEWS.indexOf(v)<VIEWS.indexOf(was)?-26:was===v?0:26);if(was!==v)glide($('.tabs'),old,tabBox(v))}}
function render(){
 if(!S)return;hpopHide(true);applyTabs();renderHead();
 if(view==='lich'){renderFilters();renderCal();renderBars();renderDay()}
 if(view==='game'){const d=gsub==='ds';if(d&&!G[gid])gid=gamesSorted()[0]?.id||null;
  put('#gsubs',[['ke','Kệ game'],['ds','Theo game']].map(([k,l])=>`<button type="button" role="tab" data-gsub="${k}" aria-pressed="${gsub===k}" aria-selected="${gsub===k}">${t(l)}</button>`).join(''));const turn=$('#gshelf').hidden!==d;$('#gshelf').hidden=d;$('#gdetail').hidden=!d;if(d&&gid){renderGameList();renderSheet()}else if(!d)renderShelf();if(turn&&$('#v-game')._moved2)enter(d?$('#gdetail'):$('#gshelf'),d?22:-22);$('#v-game')._moved2=true}
 if(view==='nam')renderYear();
 if(view==='hoso')renderProfile();
 if(view==='lol')lolOpen();
 if(view==='covua')chessOpen();
 if(view==='khoiphuc')renderRestore();
 if(view==='caidat')renderSettings();
 stick()}
/* a short column stays in view while a long one beside it scrolls */
function stick(){for(const e of document.querySelectorAll('.stick'))e.style.top=Math.min(12,innerHeight-e.offsetHeight-12)+'px'}
addEventListener('resize',stick);
function applyTabs(){
 const hide=new Set(S.config?.hideTabs||[]);
 for(const b of document.querySelectorAll('.tabs button'))b.hidden=hide.has(b.dataset.v);
 $('#tabyear').textContent=t('Năm {0}',new Date().getFullYear())}
function openGame(id){gid=id;gsub='ds';achFilter='all';aCat='';aAll=false;logN=8;setView('game');window.scrollTo({top:0})}
function openDay(k){sel=k;const d=dkey(k);month=new Date(d.getFullYear(),d.getMonth(),1);fGame='';setView('lich');window.scrollTo({top:0})}

/* ---------- restore ---------- */
let rapp=null,rsel=null;
const dayName=x=>{const d=new Date(x*1000),k=key(d),n=new Date();return k===key(n)?t('Hôm nay'):k===key(addD(n,-1))?t('Hôm qua'):cap(d.toLocaleDateString(LOC(),{weekday:'long',day:'numeric',month:'numeric',year:d.getFullYear()===n.getFullYear()?undefined:'numeric'}))};
function renderRestore(){
 const R=S.restore||[];
 if(rapp&&!R.some(g=>g.app===rapp))rapp=null;
 if(rapp)return renderRestoreGame(R.find(g=>g.app===rapp));
 const q=rq.trim().toLowerCase(),list=R.filter(g=>!q||g.name.toLowerCase().includes(q)||g.app.includes(q)),c=S.config||{};
 const main=S.mainAccountId?acctLabel(S.mainAccountId):(c.mainAccount||'—'),mi=S.mirror;
 let h=`<div class="sheet rsum"><div><div class="lab">${t('Khôi phục game')}</div><div class="t" style="font-size:30px">${t('Save của bạn, giữ trên máy này')}</div>
  <p>${c.mainAccount?t('Game chơi bằng account khác account chính ({0}) được backup lúc đang chơi và khi tắt game. Game của account chính đã có Steam Cloud nên bỏ qua.',esc(main)):t('Mọi game được backup lúc đang chơi và khi tắt game.')} ${t('Bấm vào một game để xem các mốc save.')}</p></div>
  <div class="rstat"><span>${ico('restore')}<b>${S.backupFiles||0}</b> ${t('bản')} · ${fmtMB(S.backupBytes||0)}</span>${mi?`<span class="${mi.error?'bad':'ok'}">${ico(mi.error?'x':'copy')}${mi.error?t('Bản sao thứ hai lỗi: {0}',esc(mi.error)):t('Bản sao thứ hai ở {0}: {1} bản',`<code>${esc(mi.dir)}</code>`,mi.files)}</span>`:`<span>${ico('copy')}${t('Chưa có bản sao trên ổ khác')} <button class="linkb" data-v="caidat">${t('Chọn ổ trong Cài đặt')}</button></span>`}<button class="btn" id="openroot">${t('Mở thư mục backup')}</button></div></div>`;
 h+=`<div class="row" style="margin:18px 0 12px"><input type="search" id="rq" value="${esc(rq)}" placeholder="${t('Tìm game')}" style="flex:1;min-width:220px"></div>`;
 if(!list.length)h+=`<p class="empty">${R.length?t('Không có game nào khớp.'):(c.mainAccount?t('Chưa có bản backup nào. Backup đầu tiên được tạo khi bạn tắt một game chơi bằng account phụ.'):t('Chưa có bản backup nào. Backup đầu tiên được tạo khi bạn tắt một game.'))}</p>`;
 else h+=`<div class="rgames">${list.map(g=>{const b=g.backups.find(x=>!x.preRestore)||g.backups[0];
  return `<button type="button" class="rcard" data-rapp="${g.app}" style="--c:${gOf(g.app).color}"><span class="rbg" style="${bg(g.app,'hero')}"></span><span class="rlogo">${pic(g.app,'logo','',g.name)}<b class="lgname">${esc(g.name||('App '+g.app))}</b></span>
   <span class="rtx"><b>${esc(g.name||('App '+g.app))}</b><span class="small">${t('{0} bản, {1}. Mới nhất: {2}.',g.count,fmtMB(g.disk||g.bytes),fmtDT(b.created))}</span></span>
   <span class="rch">${g.running?`<span class="chip live">${t('Đang chạy')}</span>`:''}<span class="chip">${g.installed?t('Đã cài'):t('Chưa cài')}</span></span></button>`}).join('')}</div>`;
 const keep=document.activeElement?.id==='rq';
 if(put('#v-khoiphuc',h)&&keep){const i=$('#rq');i.focus();i.setSelectionRange(i.value.length,i.value.length)}}
function renderRestoreGame(g){
 const bs=g.backups,cur=bs.find(b=>b.id===rsel)||bs.find(b=>!b.preRestore)||bs[0];rsel=cur?.id;
 // a save point belongs to the play session it was taken in; everything else stands under its day
 const ss=S.sessions.filter(s=>s.app===g.app).sort((a,b)=>b.start-a.start),groups=[];
 for(const b of bs){const s=ss.find(s=>b.created>=s.start&&b.created<=(s.live?nowS():s.end)+900),k=s?'s'+s.start:'d'+key(new Date(b.created*1000));
  let gr=groups.find(x=>x.k===k);if(!gr)groups.push(gr={k,s,list:[],at:b.created});gr.list.push(b)}
 const kind=b=>b.preRestore?'pre':b.mid?'mid':b.pinned?'pin':'end',evs=S.events.filter(e=>e.mine&&e.app===g.app);
 const h=`<button type="button" class="btn sm back" data-rback>${ico('left')}${t('Tất cả game')}</button>
 <div class="ghero rh" style="--c:${gOf(g.app).color}"><div class="gbg" style="${bg(g.app,'hero')}"></div><div class="glogo">${pic(g.app,'logo','',g.name)}<h2>${esc(g.name)}</h2></div>
  <div class="row chips">${g.running?`<span class="chip live">${t('Đang chạy')}</span>`:''}<span class="chip">${g.installed?t('Đã cài'):t('Chưa cài')}</span><span class="chip">${t('{0} bản, {1}',g.count,fmtMB(g.disk||g.bytes))}</span></div></div>
 <div class="rtwo"><div class="rtl">${groups.map(gr=>{const s=gr.s,ev=s?evs.filter(e=>e.at>=s.start-60&&e.at<=(s.live?nowS():s.end)+600):[];
  const marks=[...gr.list.map(b=>({at:b.created,b})),...ev.map(e=>({at:e.at,e}))].sort((a,b)=>b.at-a.at);
  return `<section class="rgp"><h4>${esc(dayName(gr.at))}${s?` <span class="muted">${fmtT(s.start)}–${s.live?'…':fmtT(s.end)} · ${fmtM(sessMin(s))}</span>`:''}</h4><ol>${marks.map(m=>m.e?`<li class="ev1 k-${m.e.kind}">${ico(evIcon(m.e))}<span>${fmtT(m.at)} ${esc(m.e.text)}</span></li>`:`<li class="bk ${kind(m.b)}"><button type="button" data-rsel="${esc(m.b.id)}" aria-pressed="${m.b.id===rsel}"><b>${fmtT(m.at)}</b><span>${esc(m.b.label||m.b.reason)}${m.b.pinned?' '+ico('pin'):''}</span><small>${fmtMB(m.b.bytes)}</small></button></li>`).join('')}</ol></section>`}).join('')}</div>
 <aside class="rdet card">${cur?`<h3>${esc(cur.label||cur.reason)}</h3><p class="muted">${esc(dayName(cur.created))}, ${fmtT(cur.created)}</p>
  <dl><dt>${t('Account')}</dt><dd>${esc(acctLabel(cur.account))}</dd><dt>${t('File')}</dt><dd>${cur.nFiles} · ${fmtMB(cur.bytes)}</dd>${cur.slots?.length?`<dt>${t('Slot')}</dt><dd>${esc(cur.slots.join(', '))}</dd>`:''}</dl>
  <ul class="small libs">${cur.paths.map(p=>`<li><code>${esc(p)}</code></li>`).join('')}${cur.nFiles>cur.paths.length?`<li>${t('… và {0} file khác',cur.nFiles-cur.paths.length)}</li>`:''}</ul>
  ${cur.mid&&!cur.pinned?`<p class="small muted">${t('Mốc tự lưu giữa phiên, sẽ tự xóa sau {0} ngày. Ghim lại nếu muốn giữ.',S.config?.midDays||7)}</p>`:''}
  <div class="row"><button class="btn pri remoteoff" data-rs="${g.app}" data-id="${esc(cur.id)}"${g.running?' disabled':''}>${t('Khôi phục mốc này')}</button><button class="btn" data-pin="${esc(cur.id)}" data-app="${g.app}" data-on="${cur.pinned?0:1}">${ico('pin')}${cur.pinned?t('Bỏ ghim'):t('Ghim')}</button><button class="btn remoteoff" data-openbk="${g.app}">${t('Mở thư mục')}</button></div>
  ${g.running?`<p class="small muted">${t('Tắt game trước khi khôi phục.')}</p>`:''}`:''}</aside></div>`;
 put('#v-khoiphuc',h)}
function pinDialog(app,id){
 $('#dlgbody').innerHTML=`<h2 style="font-size:28px">${t('Ghim mốc này')}</h2><p class="muted small">${t('Bản đã ghim không bao giờ tự xóa. Đặt tên để sau này dễ tìm, hoặc để trống.')}</p><input type="text" id="pinl" maxlength="60" style="width:100%" placeholder="${t('Ví dụ: trước boss cuối')}"><div class="row" style="justify-content:flex-end;margin-top:14px"><button class="btn" id="pcancel">${t('Hủy')}</button><button class="btn pri" id="pok">${t('Ghim')}</button></div>`;
 const dlg=$('#dlg'),go=async()=>{const l=$('#pinl').value.trim();dlg.close();if(await api(`/api/pin?app=${app}&id=${encodeURIComponent(id)}&on=1&label=${encodeURIComponent(l)}`))load()};
 dlg.showModal();$('#pcancel').onclick=()=>dlg.close();$('#pok').onclick=go;$('#pinl').onkeydown=e=>{if(e.key==='Enter')go()}}

/* ---------- clicks of these pages ---------- */
document.addEventListener('click',async e=>{
 const b=e.target.closest('button');if(!b||b.disabled)return;const ds=b.dataset;
 if(ds.bars){barMode=ds.bars;LS.set('bars',barMode);return renderBars()}
 if(ds.ses){sesStyle=ds.ses;LS.set('ses',sesStyle);return renderDay()}
 if(ds.mgo){const d=dkey(ds.mgo);month=new Date(d.getFullYear(),d.getMonth(),1);if(view==='lich'){barMode='day';LS.set('bars','day');sel=null;render()}else{sel=null;setView('lich')}return}
 if(ds.day)return openDay(ds.day);
 if(ds.gmenu)return gameMenu(b,ds.gmenu);
 if(ds.gsub){gsub=ds.gsub;if(gsub==='ke')gid=null;return setView('game')}
 if(ds.done)return doneDialog(ds.done);
 if(ds.finadd!==undefined)return finPicker();
 if(ds.logmore!==undefined){logN+=30;return renderSheet()}
 if(ds.fin)return setFinished(ds.fin,true,ds.at);
 if(ds.finskip){await api(`/api/finished?app=${ds.finskip}&skip=1`);return load()}
 if(ds.finall!==undefined){for(const g of finGuess())await api(`/api/finished?app=${g.id}&on=1&at=${endAch(g).mineAt}`);return load()}
 if(ds.rapp){rapp=ds.rapp;rsel=null;renderRestore();return window.scrollTo({top:0})}
 if(ds.rback!==undefined){rapp=null;return renderRestore()}
 if(ds.rsel){rsel=ds.rsel;return renderRestore()}
 if(ds.pin){if(ds.on==='1')return pinDialog(ds.app,ds.pin);if(await api(`/api/pin?app=${ds.app}&id=${encodeURIComponent(ds.pin)}&on=0`))load()}
});
document.addEventListener('input',e=>{if(e.target.id==='sq'){sq=e.target.value;renderFind()}});
