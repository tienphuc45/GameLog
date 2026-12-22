/* ---------- the year: one page per calendar year, the running one keeps writing itself ---------- */
let yearSel=null; // null = whatever year it is now, so the page moves on by itself on 1 January
const firstYear=()=>Math.min(new Date((S.logSince||S.trackingSince||nowS())*1000).getFullYear(),...(S.sessions.length?[new Date(S.sessions.reduce((a,s)=>Math.min(a,s.start),Infinity)*1000).getFullYear()]:[9999]));
function yearData(y){
 const a0=new Date(y,0,1).getTime()/1000,a1=new Date(y+1,0,1).getTime()/1000,p=y+'-';
 const day={},per={},ss=[],perDay={},mon=[...Array(12)].map(()=>({m:0,per:{}}));
 for(const s of S.sessions){const e=s.live?nowS():s.end;if(e<=a0||s.start>=a1)continue;ss.push(s);
  for(const [k,m] of splitByDay(s)){if(!k.startsWith(p))continue;day[k]=(day[k]||0)+m;(per[s.app]=per[s.app]||{m:0,n:0,days:new Set()}).m+=m;per[s.app].days.add(k);(perDay[k]=perDay[k]||{})[s.app]=(perDay[k][s.app]||0)+m;
   const q=mon[+k.slice(5,7)-1];q.m+=m;q.per[s.app]=(q.per[s.app]||0)+m}
  if(s.start>=a0&&per[s.app])per[s.app].n++}
 return {y,a0,a1,day,per,ss,mon,perDay,top:Object.entries(per).sort((a,b)=>b[1].m-a[1].m),tot:Object.values(day).reduce((a,b)=>a+b,0),
  ev:S.events.filter(e=>e.mine&&e.at>=a0&&e.at<a1),ach:S.games.reduce((q,g)=>q+(g.stats?.achievements||[]).filter(a=>a.mine&&a.mineAt>=a0&&a.mineAt<a1).length,0)}}
function streakOf(day){let best=0,run=0,bs='',from='',prev=null;for(const k of Object.keys(day).sort()){run=prev&&key(addD(dkey(prev),1))===k?run+1:1;if(run===1)from=k;if(run>best){best=run;bs=from}prev=k}return {n:best,from:bs}}
function yearHeat(D){
 const j1=new Date(D.y,0,1),lead=(j1.getDay()+6)%7,n=Math.round((new Date(D.y+1,0,1)-j1)/864e5),today=key(new Date());
 const vs=Object.values(D.day).sort((a,b)=>a-b),q=f=>vs[Math.floor(vs.length*f)]||0,lv=m=>!m?0:m<=q(.25)?1:m<=q(.5)?2:m<=q(.8)?3:4;
 let cells='<i class="x"></i>'.repeat(lead),labs='';let lastM=-1;
 for(let i=0;i<n;i++){const d=addD(j1,i),k=key(d),m=D.day[k]||0,w=Math.floor((lead+i)/7);
  if(d.getMonth()!==lastM&&d.getDate()<=7){lastM=d.getMonth();labs+=`<span style="grid-column:${w+1}">${esc(d.toLocaleDateString(LOC(),{month:'short'}))}</span>`}
  const ttl=cap(d.toLocaleDateString(LOC(),{weekday:'short',day:'numeric',month:'numeric'}));
  cells+=m?`<button type="button" class="l${lv(m)}" data-day="${k}" aria-label="${esc(ttl+': '+fmtM(m))}"></button>`:`<i class="${k>today?'f':'l0'}"></i>`}
 yearHeat.D=D;const bd=Object.entries(D.day).sort((a,b)=>b[1]-a[1])[0];
 return `<div class="yheat"><div class="heat scroll"><div class="hin"><div class="hmon">${labs}</div><div class="hg">${cells}</div></div><div class="hkey muted small">${t('ít')} <i class="l1"></i><i class="l2"></i><i class="l3"></i><i class="l4"></i> ${t('nhiều')}</div></div><aside class="yday" id="yday" aria-live="polite">${bd?yearDay(D,bd[0],1):''}</aside></div>`}
/* the day under the pointer, always in the same place beside the grid */
function yearDay(D,k,best){const g=Object.entries(D.perDay[k]||{}).sort((a,b)=>b[1]-a[1]),d=dkey(k);
 return `<div class="ydl"><span class="yd0">${best?t('Ngày chơi nhiều nhất'):'&nbsp;'}</span><h4>${esc(cap(d.toLocaleDateString(LOC(),{weekday:'long',day:'numeric',month:'long'})))}</h4><b class="ydt">${fmtM(D.day[k]||0)}</b></div><ul>${g.slice(0,4).map(([a,m])=>`<li><span class="thumb" style="--c:${gOf(a).color}">${pic(a,'cover')}</span><span>${esc(gOf(a).name)}</span><b>${fmtM(m)}</b></li>`).join('')}</ul>${g.length>4?`<small class="muted">${t('+{0} game khác',g.length-4)}</small>`:''}`}
for(const ev of ['pointerover','focusin'])document.addEventListener(ev,e=>{const b=e.target.closest?.('.hg button[data-day]'),box=$('#yday');if(!b||!box||!yearHeat.D||box._k===b.dataset.day)return;box._k=b.dataset.day;box.innerHTML=yearDay(yearHeat.D,b.dataset.day);
 $('.hg .cur')?.classList.remove('cur');b.classList.add('cur')});
function yearRecords(D){
 const own=D.ss.filter(s=>s.start>=D.a0&&!s.live),out=[],dt=x=>new Date(x*1000).toLocaleDateString(LOC(),{day:'numeric',month:'numeric'});
 const long=own.filter(s=>s.end-s.start<36000).reduce((a,s)=>!a||s.end-s.start>a.end-a.start?s:a,null);
 if(long)out.push([long.app,t('Phiên dài nhất'),fmtM((long.end-long.start)/60),`${gOf(long.app).name}, ${dt(long.start)}`,key(new Date(long.start*1000))]);
 const bd=Object.entries(D.day).sort((a,b)=>b[1]-a[1])[0];
 if(bd){const g=Object.entries(D.perDay[bd[0]]).sort((a,b)=>b[1]-a[1])[0];out.push([g[0],t('Ngày chơi nhiều nhất'),fmtM(bd[1]),cap(dkey(bd[0]).toLocaleDateString(LOC(),{weekday:'long',day:'numeric',month:'numeric'})),bd[0]])}
 const late=own.map(s=>{const e=new Date(s.end*1000),h=e.getHours()+e.getMinutes()/60;return [s,h]}).filter(([s,h])=>h<6.5).sort((a,b)=>b[1]-a[1])[0];
 if(late)out.push([late[0].app,t('Đêm khuya nhất'),fmtT(late[0].end),t('tắt {0} ngày {1}',gOf(late[0].app).name,dt(late[0].end)),key(new Date(late[0].start*1000))]);
 const st=streakOf(D.day);if(st.n>1){const last=Object.entries(D.perDay[st.from]||{}).sort((a,b)=>b[1]-a[1])[0];out.push([last?.[0],t('Chuỗi ngày liên tiếp'),t('{0} ngày',st.n),t('từ {0}',dkey(st.from).toLocaleDateString(LOC(),{day:'numeric',month:'numeric'})),st.from])}
 const mg=Object.entries(D.perDay).sort((a,b)=>Object.keys(b[1]).length-Object.keys(a[1]).length)[0];
 if(mg&&Object.keys(mg[1]).length>2)out.push([Object.keys(mg[1])[0],t('Nhiều game nhất một ngày'),t('{0} game',Object.keys(mg[1]).length),dkey(mg[0]).toLocaleDateString(LOC(),{day:'numeric',month:'numeric'}),mg[0]]);
 const ded=D.top.filter(([,v])=>v.days.size>=5).sort((a,b)=>b[1].days.size-a[1].days.size)[0];
 if(ded)out.push([ded[0],t('Game bền bỉ nhất'),t('{0} ngày',ded[1].days.size),gOf(ded[0]).name,null]);
 return out}
function yearLog(D){
 const L=[],first={};for(const s of S.sessions)if(!(first[s.app]<=s.start))first[s.app]=s.start;
 const started=S.logSince||0;
 for(const [app,at] of Object.entries(first))if(at>=D.a0&&at<D.a1&&at>started+86400*3&&(D.per[app]?.m||0)>=20)L.push({at,app,ic:'pad',tx:t('Bắt đầu chơi')});
 for(const app of Object.keys(S.finished||{}))finishes(app).forEach((at,i)=>{if(at>=D.a0&&at<D.a1)L.push({at,app,ic:'flag',tx:i?t('Phá đảo lần {0}',i+1):t('Phá đảo'),big:1})});
 for(const g of S.games)for(const a of g.stats?.achievements||[])if(a.mine&&a.cat==='ket'&&a.mineAt>=D.a0&&a.mineAt<D.a1&&!isFin(g.id))L.push({at:a.mineAt,app:g.id,ic:'ach',tx:t('Mở kết thúc: {0}',a.name)});
 // hours milestones, over the whole year and per game
 let sum=0;const gsum={},marks=[100,250,500,750,1000,1500,2000],gm=[50,100,200,300,500,1000];
 for(const s of [...D.ss].sort((a,b)=>a.start-b.start)){const a=Math.max(s.start,D.a0),b=Math.min(s.live?nowS():s.end,D.a1),h=(b-a)/3600;
  for(const m of marks)if(sum<m&&sum+h>=m)L.push({at:a+(m-sum)*3600,app:s.app,ic:'clock',tx:t('Đạt {0} giờ chơi trong năm',nf.format(m)),plain:1});
  sum+=h;const g0=gsum[s.app]||0;for(const m of gm)if(g0<m&&g0+h>=m)L.push({at:a+(m-g0)*3600,app:s.app,ic:'clock',tx:t('Tròn {0} giờ trong năm nay',m)});gsum[s.app]=g0+h}
 return L.sort((a,b)=>b.at-a.at)}
let yAll=false;
function renderYear(){
 const now=new Date(),cy=now.getFullYear(),y=yearSel??cy,D=yearData(y),fy=firstYear(),P=y>fy?yearData(y-1):null,run=y===cy;
 const dayN=run?Math.round((dkey(key(now))-new Date(y,0,1))/864e5)+1:Math.round((new Date(y+1,0,1)-new Date(y,0,1))/864e5),nd=Object.keys(D.day).length;
 const finN=app=>finishes(app).filter(at=>at>=D.a0&&at<D.a1).length,finIn=app=>finN(app)>0,fin=Object.keys(S.finished||{}).filter(finIn).length,boss=D.ev.filter(e=>e.kind==='boss').length;
 let same='';if(P&&P.tot){const ref=run?Object.entries(P.day).filter(([k])=>k.slice(5)<=key(now).slice(5)).reduce((a,[,m])=>a+m,0):P.tot;if(ref){const d=(D.tot-ref)/ref*100;same=`<span class="cmp">${ico(d>=0?'up':'down')}${Math.abs(Math.round(d))}% ${run?t('so với cùng lúc này năm {0}',y-1):t('so với năm {0}',y-1)}</span>`}}
 let h=`<div class="yhero"><div class="ybg" aria-hidden="true">${D.top.length?slices(D.top.slice(0,5).map(([app,v])=>({app,w:v.m})),'hero',9):''}</div>
  <div class="ynav"><button type="button" class="btn hb" data-yr="${y-1}"${y<=fy?' disabled':''} aria-label="${t('Năm trước')}">${ico('left')}</button><b>${y}</b><button type="button" class="btn hb" data-yr="${y+1}"${y>=cy?' disabled':''} aria-label="${t('Năm sau')}">${ico('right')}</button><span class="ystate">${run?`<i></i>${t('đang ghi, ngày thứ {0} của năm',dayN)}`:t('đã khép lại')}</span></div>
  <div class="ybig"><b>${fmtH(D.tot/60)}</b><span>${t('giờ chơi')}</span></div>${same}
  <div class="yfigs">${[[nd,t('ngày có chơi'),t('{0}% số ngày',pct(nd,dayN))],[D.top.length,t('game'),''],[D.ss.filter(s=>s.start>=D.a0).length,t('phiên'),nd?t('{0} mỗi ngày chơi',fmtM(D.tot/nd)):''],[D.ach,t('{0} achievement','').trim(),boss?t('{0} boss',boss):''],[fin,t('game phá đảo'),'']].map(f=>`<div><b>${nf.format(f[0])}</b><span>${f[1]}</span><small>${f[2]}</small></div>`).join('')}</div></div>`;
 if(!D.top.length){put('#v-nam',h+`<div class="ynew"><h2>${t('Năm {0} bắt đầu từ trang trắng',y)}</h2><p class="muted">${t('Mọi phiên chơi từ 1/1/{0} được ghi vào đây. Các năm trước vẫn còn nguyên, bấm ‹ để xem lại.',y)}</p></div>`);return}
 h+=`<section class="ysec"><h3>${t('Từng ngày trong năm')}${help(t('Mỗi ô là một ngày, càng đậm càng chơi nhiều. Rê chuột để xem ngày đó ở khung bên cạnh, bấm để mở trong Lịch.'),'click')}</h3>${yearHeat(D)}</section>`;
 const mrows=D.mon.map((q,i)=>{const nm=cap(new Date(y,i,1).toLocaleDateString(LOC(),{month:'long'})),g=Object.entries(q.per).sort((a,b)=>b[1]-a[1]),fut=run&&i>now.getMonth();
  return {label:nm,lab:`<em>${LANG==='vi'?'T'+(i+1):esc(new Date(y,i,1).toLocaleDateString(LOC(),{month:'short'}))}</em>${g[0]?`<img src="${art(g[0][0],'cover')}" alt="" loading="lazy">`:'<s></s>'}`,v:q.m/60,tip:q.m?tipList(`${nm} · ${fmtM(q.m)}`,g.slice(0,6).map(x=>[x[0],fmtM(x[1])]),g.length>6?t('+{0} game khác',g.length-6):''):`<h4>${nm}</h4><div class="muted small">${fut?t('chưa tới'):t('Không chơi')}</div>`,data:`data-mgo="${y}-${pad(i+1)}-01"${fut?' disabled':''}`,sel:run&&i===now.getMonth()}});
 h+=`<section class="ysec"><h3>${t('Từng tháng')}${help(t('Bìa dưới mỗi cột là game chơi nhiều nhất tháng đó. Rê chuột lên cột để xem từng game, bấm để mở tháng đó trong Lịch.'),'cols')}</h3>${columns('ycols',mrows,{unit:'h',h:190})}</section>`;
 const lim=yAll?D.top.length:10,mx=D.top[0][1].m;
 h+=`<div class="ytwo"><section class="ysec"><h3>${t('Game đã chơi trong năm')}</h3><ol class="ytop">${D.top.slice(0,lim).map(([app,v],i)=>{const g=gOf(app);return `<li><button type="button" data-g="${app}" style="--c:${g.color}"><span class="rk">${i+1}</span><span class="thumb">${pic(app,'cover')}</span><span class="nt"><b>${esc(g.name)}${finIn(app)?` <span class="fl" title="${finN(app)>1?t('Phá đảo {0} lần',finN(app)):t('Đã phá đảo')}">${ico('flag').repeat(Math.min(8,finN(app)))}${finN(app)>8?' ×'+finN(app):''}</span>`:''}</b><i style="width:${Math.max(1,v.m/mx*100)}%"></i><small>${t('{0} phiên, {1} ngày',v.n,v.days.size)}</small></span><span class="hh">${fmtH(v.m/60)}h</span></button></li>`}).join('')}</ol>${D.top.length>10?`<button type="button" class="btn pmore" data-yall>${yAll?t('Thu gọn'):t('Xem tất cả {0} game',D.top.length)}</button>`:''}</section><div>`;
 const rec=yearRecords(D);
 if(rec.length)h+=`<section class="ysec"><h3>${t('Đáng nhớ')}</h3><div class="yrec">${rec.map(r=>`<${r[4]?`button type="button" data-day="${r[4]}"`:'div'} class="yr" style="--c:${gOf(r[0]).color}"><span class="rbg" style="${bg(r[0],'hero')}"></span><span class="yrt"><small>${esc(r[1])}</small><b>${esc(r[2])}</b><span>${esc(r[3])}</span></span><span class="yrl">${pic(r[0],'logo')}</span></${r[4]?'button':'div'}>`).join('')}</div></section>`;
 const L=yearLog(D);let mo='';
 h+=`<section class="ysec"><h3>${t('Nhật ký trong năm')}</h3>${L.length?`<ol class="ylog">${L.map(x=>{const d=new Date(x.at*1000),m=cap(d.toLocaleDateString(LOC(),{month:'long'})),hd=m!==mo?`<li class="mo">${esc(m)}</li>`:'';mo=m;return `${hd}<li class="${x.big?'big':''}"><button type="button" class="dl" data-day="${key(d)}"><b>${d.getDate()}</b></button><span class="thumb">${pic(x.app,'cover')}</span><span>${x.plain?`<b>${esc(x.tx)}</b><small>${esc(t('khi đang chơi {0}',gOf(x.app).name))}</small>`:`<b>${esc(gOf(x.app).name)}</b><small>${ico(x.ic)}${esc(x.tx)}</small>`}</span></li>`}).join('')}</ol>`:`<p class="muted">${t('Lần đầu chơi một game, phá đảo và các mốc giờ sẽ hiện ở đây.')}</p>`}</section></div></div>`;
 if(put('#v-nam',h))aimAll()}
document.addEventListener('click',e=>{const b=e.target.closest('button');if(!b||b.disabled)return;
 if(b.dataset.yr){const v=+b.dataset.yr;yearSel=v===new Date().getFullYear()?null:v;yAll=false;renderYear()}
 if(b.dataset.yall!==undefined){yAll=!yAll;renderYear()}});
