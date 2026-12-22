/* ---------- the player: Steam's name, picture and background on top, then habits, genres and games ---------- */
let ME=null,meAt=0;
async function meFetch(){
 if(demo){ME={id:''};return}
 if(ME&&Date.now()-meAt<(ME.v?6e5:6e4))return;meAt=Date.now();
 try{ME=await (await fetch('/api/steam/me',{cache:'no-store'})).json()}catch(e){return}
 if(view==='hoso')renderProfile()}
const simg=k=>`/api/steam/img?k=${k}&v=${ME?.v||0}`;
const gico=k=>ico('g-'+(k||'other'),'gi0');
function profHead(o){
 const m=ME||{},nm=m.name||(S.mainAccountId?acctName(S.mainAccountId):'')||t('Người chơi'),n=S.games.filter(g=>g.play.hours>0).length;
 return framed(`<div class="pcard${m.back?' has':''}" id="pcard">${m.back?`<div class="pback" style="background-image:url('${simg('back')}')"></div>${m.video&&!REMOTE?`<video class="pback" muted loop playsinline preload="none" data-src="${simg('video')}"></video>`:''}`:''}
  <span class="pav${m.frame?' fr':''}">${m.avatar?`<img src="${simg('avatar')}" alt="">`:`<b>${esc(nm.slice(0,1))}</b>`}${m.frame?`<img class="pfr" src="${simg('frame')}" alt="">`:''}</span>
  <div class="pwho"><h2>${esc(nm)}${m.level?` <span class="plv" title="${t('Cấp Steam')}">${m.level}</span>`:''}</h2><p class="ptt">${esc(o.title||'')}</p><p class="phr"><b>${fmtH(o.hours)}</b> ${t('giờ')} <i></i> <b>${n}</b> ${t('game')} <i></i> <b>${nf.format(o.sessions||S.sessions.length)}</b> ${t('phiên')}</p></div>
  <ul class="ptr">${o.traits.slice(0,4).map(x=>`<li class="${x.tone}"><b>${esc(x.label)}</b><span>${esc(x.reason)}</span></li>`).join('')}</ul>${frBtn()}</div>`,'t-'+frameTheme())}
function renderProfile(){
 meFetch();
 const o=S.overall,max=Math.max(...o.hourBins,1),wmax=Math.max(...o.weekBins,1),q=pq.trim().toLowerCase(),played=S.games.filter(g=>g.play.hours>=1);
 const genres=[...new Set(played.filter(g=>g.genre).map(g=>g.genre))].sort(),styles=[...new Set(played.map(g=>g.profile?.title).filter(Boolean))].sort();
 if(pGenre&&!genres.includes(pGenre))pGenre='';if(pStyle&&!styles.includes(pStyle))pStyle='';
 const gmax=Math.max(...o.genres.map(x=>x.value),1e-9),cmp=(SORTS[psort]||SORTS.hours)[1],unk=t('Chưa rõ phong cách');
 const gs=played.filter(g=>(!pGenre||g.genre===pGenre)&&(!pStyle||g.profile?.title===pStyle)&&(!q||g.name.toLowerCase().includes(q)||(g.genre||'').toLowerCase().includes(q)||(g.persona?.name||'').toLowerCase().includes(q)||(g.profile?.title||'').toLowerCase().includes(q))).sort(cmp);
 const wk=[...Array(7)].map((_,i)=>new Date(2024,0,1+i).toLocaleDateString(LOC(),{weekday:'long'})),bh=o.hourBins.indexOf(Math.max(...o.hourBins));
 const ih=(n,txt,h='')=>`<h3 class="ih">${ico(n)}${txt}${h}</h3>`;
 const top=[...S.games].sort((a,b)=>b.play.hours-a.play.hours).filter(g=>g.play.hours>0).slice(0,9),best=`<b>${pad(bh)}:00–${pad((bh+1)%24)}:00</b> ${t('hay chơi nhất')}, ${fmtH(o.hourBins[bh])} ${t('tiếng')}`;
 let h=profHead(o);
 if(top.length)h+=`<div class="ptop">${top.map(g=>{const st=g.stats,fin=finishes(g.id),d=[[nf.format(g.play.sessions),t('phiên')],[nf.format(g.play.daysActive||0),t('ngày có chơi')],[fmtM(g.play.avgMin||0),t('mỗi phiên')],[fmtM(g.play.longestMin||0),t('phiên dài nhất')]];
  return `<button type="button" class="pt1" data-g="${g.id}" style="--c:${g.color}"><span class="ph0">${pic(g.id,'cover')}</span><span class="ph1" data-foc="${g.id}" style="${bg(g.id,'hero')}"></span><span class="plg">${pic(g.id,'logo','',g.name)}<b>${esc(g.name)}</b></span>
   <span class="ptx"><span class="pt2"><b>${fmtH(g.play.hours)}<em>h</em></b><span class="ptn">${esc(g.name)}</span></span>
   <span class="pt3"><span><span class="pd">${d.map(x=>`<span><b>${x[0]}</b>${x[1]}</span>`).join('')}</span><span class="pd2">${g.play.last?t('chơi gần nhất {0}',fmtD(g.play.last)):''}${fin.length?` <i class="fls" title="${t('Phá đảo {0} lần',fin.length)}">${ico('flag').repeat(Math.min(5,fin.length))}</i>`:''}</span>${st?.total?`<span class="pda"><i style="width:${st.mine/st.total*100}%"></i></span><span class="pd2">${t('Achievement')} ${st.mine}/${st.total}</span>`:''}</span></span></span></button>`}).join('')}</div>`;
 h+=`<div class="two" style="margin-top:26px"><div>${ih('clock',t('Giờ trong ngày bạn hay chơi'),help(t('Mỗi cột là một giờ trong ngày. Rê chuột lên một cột để xem số tiếng.'),'cols'))}<div class="hinfo" id="hinfo" aria-live="polite" data-best="${esc(best)}">${best}</div><div class="hbars" id="hbars">${o.hourBins.map((v,i)=>`<i data-h="${i}" data-v="${v}" style="height:${v/max*100}%" tabindex="0" aria-label="${i}:00 · ${fmtH(v)} ${t('tiếng')}"></i>`).join('')}</div><div class="hlab">${o.hourBins.map((v,i)=>`<span>${i%3===0?i:''}</span>`).join('')}</div>
  ${ih('week',t('Theo ngày trong tuần'))}<div class="rows">${wk.map((n,i)=>`<div class="r"><span>${esc(cap(n))}</span><i style="width:${o.weekBins[i]/wmax*100}%"></i><span class="num">${fmtH(o.weekBins[i])}h</span></div>`).join('')}</div></div>
  <div>${ih('tag',t('Thể loại'),help(t('Rê chuột hoặc chạm vào một thể loại để xem từng game.'),'rows'))}<div class="rows grows" id="grows">${o.genres.map((x,i)=>`<div class="r" data-gi="${i}" tabindex="0">${gico(x.key)}<span class="gn"><b>${esc(x.name)}</b><i style="width:${Math.max(1.5,x.value/gmax*100)}%"></i></span><span class="gth" aria-hidden="true">${(x.games||[]).slice(0,3).map(y=>`<span class="thumb" style="--c:${gOf(y.name).color}">${pic(y.name,'cover')}</span>`).join('')}</span><span class="num">${fmtH(x.value)}<em>h</em></span></div>`).join('')}<div class="gpop" id="gpop" hidden></div></div></div></div>`;
 h+=`${ih('grid',t('Từng game'),help(t('Rê chuột lên một game để xem vì sao GameLog xếp bạn vào phong cách đó, bấm để mở trang của game.'),'tile'))}<div class="row" style="margin-bottom:14px"><input type="search" id="pq" value="${esc(pq)}" placeholder="${t('Tìm tên game hoặc thể loại')}" style="flex:1;min-width:220px">
  <select id="pgenre" aria-label="${t('Thể loại')}"><option value="">${t('Tất cả thể loại')}</option>${genres.map(x=>`<option value="${esc(x)}"${x===pGenre?' selected':''}>${esc(x)}</option>`).join('')}</select>
  <select id="pstyle" aria-label="${t('Tất cả cách chơi')}"><option value="">${t('Tất cả cách chơi')}</option>${styles.map(x=>`<option value="${esc(x)}"${x===pStyle?' selected':''}>${esc(x)}</option>`).join('')}</select>
  <select id="psort" aria-label="${t('Sắp xếp')}">${Object.entries(SORTS).map(([k,v])=>`<option value="${k}"${k===psort?' selected':''}>${t('Sắp xếp')}: ${t(v[0])}</option>`).join('')}</select></div>`;
 const LIMIT=12,shown=pAll?gs:gs.slice(0,LIMIT);
 h+=gs.length?`<div class="pgs">${shown.map(g=>{const has=g.persona?.name&&g.persona.name!==unk,why=(has?g.persona.evidence:(g.profile.traits||[]).map(x=>x.label+'. '+x.reason))||[],st=g.stats;
   return `<button type="button" class="pg" data-g="${g.id}" style="--c:${g.color}"${why.length?` data-tip="${esc(`<h4>${esc(has?g.persona.name:g.profile.title)}</h4><ul class="why">${why.slice(0,5).map(x=>`<li>${esc(x)}</li>`).join('')}</ul>`)}"`:''}><span class="thumb">${pic(g.id,'cover')}</span><span class="pgt"><b>${esc(g.name)}</b><span class="pgh">${fmtH(g.play.hours)}<em>${t('giờ')}</em></span><span class="pgc">${gico(g.gk)}${esc(has?g.persona.name:g.profile.title)}</span>${st?.total?`<span class="pga" title="${t('Achievement')} ${st.mine}/${st.total}"><i style="width:${st.mine/st.total*100}%"></i></span>`:''}</span></button>`}).join('')}</div>${gs.length>LIMIT?`<button class="btn pmore" id="pmore" aria-expanded="${pAll}">${pAll?t('Thu gọn'):t('Xem tất cả {0} game',gs.length)}</button>`:''}`:`<p class="empty">${t('Không có game nào khớp.')}</p>`;
 const keep=document.activeElement?.id==='pq';
 const was=put('#v-hoso',h);if(was){fitCard();aimAll();cardRO.disconnect();for(const e of document.querySelectorAll('#pcard,#pcard .pwho'))cardRO.observe(e)}
 if(was&&keep){const i=$('#pq');i.focus();i.setSelectionRange(i.value.length,i.value.length)}}
// avatar, name and hours take a bit over half the card: measured at size 1, then all of them scaled together (--s)
function fitCard(){
 const c=$('#pcard');if(!c||!c.clientWidth)return;
 if(matchMedia('(max-width:600px)').matches){c.style.removeProperty('--s');return}
 const a=c.querySelector('.pav'),w=c.querySelector('.pwho'),span=()=>w.offsetLeft+w.offsetWidth-a.offsetLeft,set=s=>c.style.setProperty('--s',(s=Math.max(.6,Math.min(2.3,s))).toFixed(3));
 c.classList.add('fit');set(1);const want=c.offsetWidth*.55;let s=want/span();set(s);s=Math.max(.6,Math.min(2.3,s));
 if(s>.6&&s<2.3)set(s*want/span()); // glyphs do not grow exactly in step
 c.classList.remove('fit')}
const cardRO=new ResizeObserver(()=>requestAnimationFrame(fitCard));
document.fonts.ready.then(fitCard);document.fonts.addEventListener('loadingdone',fitCard);
// the moving background plays only while the pointer is on it
document.addEventListener('pointerover',e=>{const c=e.target.closest?.('#pcard'),v=$('#pcard video');if(!v)return;
 if(c){if(!v.src&&!matchMedia('(prefers-reduced-motion:reduce)').matches)v.src=v.dataset.src;if(v.src&&v.paused)v.play().then(()=>v.classList.add('on')).catch(()=>{})}else if(!v.paused){v.pause();v.classList.remove('on')}});
// genre rows: hovering, focusing or tapping one lists its games and their hours
function showGenre(r){
 const box=$('#grows'),pop=$('#gpop');if(!box||!pop)return;const x=S.overall.genres[+r.dataset.gi];if(!x)return;
 for(const e of box.querySelectorAll('.r'))e.classList.toggle('on',e===r);
 const gs=(x.games||[]).map(y=>({g:gOf(y.name),h:y.value})),top=gs.slice(0,8);
 pop.innerHTML=`<h4>${esc(x.name)} · ${fmtH(x.value)} ${t('giờ')}</h4><div class="gl2">${top.map(({g,h})=>`<div class="gr"><span class="thumb" style="--c:${g.color}">${pic(g.id,'cover')}</span><span>${esc(g.name)}</span><span class="num">${fmtH(h)}<em>${t('giờ')}</em></span></div>`).join('')}</div>${gs.length>top.length?`<div class="small muted" style="margin-top:4px">${t('+{0} game khác',gs.length-top.length)}</div>`:''}`;
 pop.hidden=false;const below=r.getBoundingClientRect().bottom+pop.offsetHeight+16<innerHeight||r.getBoundingClientRect().top<pop.offsetHeight+16;pop.style.top=(below?r.offsetTop+r.offsetHeight+6:r.offsetTop-pop.offsetHeight-6)+'px'}
function hideGenre(){const pop=$('#gpop');if(pop)pop.hidden=true;for(const e of document.querySelectorAll('#grows .r.on'))e.classList.remove('on')}
document.addEventListener('pointerover',e=>{const r=e.target.closest?.('#grows .r');if(r)showGenre(r)});
document.addEventListener('focusin',e=>{const r=e.target.closest?.('#grows .r');if(r)showGenre(r)});
document.addEventListener('pointerout',e=>{if(e.target.closest?.('#grows')&&!e.relatedTarget?.closest?.('#grows'))hideGenre()});
document.addEventListener('focusout',e=>{if(e.target.closest?.('#grows .r')&&!e.relatedTarget?.closest?.('#grows .r'))hideGenre()});
