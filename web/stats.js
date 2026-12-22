/* ---------- pieces shared by the League and chess pages ---------- */
const nInt=v=>nf0.format(Math.round(v||0));
let nf0=new Intl.NumberFormat('vi-VN',{maximumFractionDigits:0});
const n1=v=>nf.format(Math.round((v||0)*10)/10);
const big=v=>{v=v||0;return v>=1e6?`${nf.format(Math.round(v/1e5)/10)}${LANG==='vi'?' triệu':LANG==='de'?' Mio.':'M'}`:v>=1e4?`${nInt(v/1e3)}k`:nInt(v)};
const sumBy=(a,f)=>a.reduce((q,x)=>q+(f(x)||0),0);
const avg=(a,f)=>a.length?sumBy(a,f)/a.length:0;
const tile=(v,l,s='',c='',i='')=>`<div class="tl ${c}"><b>${i}${v}</b><span>${l}</span>${s?`<small>${s}</small>`:''}</div>`;
const panel=(title,body,cls='',sub='',hint='',an='')=>`<section class="pn ${cls}"><h3>${title}${hint?help(hint,an):''}</h3>${sub?`<p class="muted small ps">${sub}</p>`:''}${body}</section>`;
// one bar split into named parts, with the names and shares under it
const split=(parts)=>{const T=sumBy(parts,p=>p.v)||1;return `<div class="spl"><div class="sb0">${parts.filter(p=>p.v>0).map(p=>`<i style="flex:${(p.v/T*100).toFixed(2)};background:${p.c}" data-tip="${esc(`<h4>${p.n}</h4>${p.t||nInt(p.v)} · ${Math.round(p.v/T*100)}%`)}"></i>`).join('')}</div><ul>${parts.map(p=>`<li><i style="background:${p.c}"></i>${p.n} <b>${p.t||nInt(p.v)}</b> <span class="muted">${Math.round(p.v/T*100)}%</span></li>`).join('')}</ul></div>`};
// horizontal bars: rows=[[label html, value, text, tip]]
const hrows=(rows,o={})=>{const m=Math.max(...rows.map(r=>r[1]),1e-9);return `<div class="hr ${o.cls||''}">${rows.map(r=>`<div${r[3]?` data-tip="${esc(r[3])}"`:''}><span class="hl">${r[0]}</span><span class="ht"><i style="width:${Math.max(r[1]>0?1.5:0,r[1]/m*100).toFixed(1)}%${r[4]?`;background:${r[4]}`:''}"></i></span><span class="hv">${r[2]}</span></div>`).join('')}</div>`};
// weekday × hour grid; cells[wd][h]={n,t}
function weekGrid(cells,unit){const all=cells.flat().map(c=>c.n),m=Math.max(...all,1);
 const wd=[...Array(7)].map((_,i)=>new Date(2024,0,1+i).toLocaleDateString(LOC(),{weekday:'short'}));
 return `<div class="wgrid"><span></span>${[...Array(24)].map((_,h)=>`<em>${h%3?'':h}</em>`).join('')}${cells.map((r,i)=>`<span>${esc(wd[i])}</span>${r.map((c,h)=>`<i style="--o:${c.n?(.16+.84*c.n/m).toFixed(2):0}" data-tip="${esc(`<h4>${cap(wd[i])}, ${h}h</h4>${c.n} ${unit}${c.t?` · ${c.t}`:''}`)}"></i>`).join('')}`).join('')}</div>`}
/* line chart: series=[{n,c,pts:[[x,y]]}], x in unix seconds; hover reads the nearest point of every line */
function lines(id,series,o={}){
 const pts=series.flatMap(s=>s.pts);if(!pts.length)return '';
 let x0=Math.min(...pts.map(p=>p[0])),x1=Math.max(...pts.map(p=>p[0])),y0=o.y0??Math.min(...pts.map(p=>p[1])),y1=o.y1??Math.max(...pts.map(p=>p[1]));if(x1===x0)x1=x0+1;
 const st=niceStep(Math.max(o.minSpan||1,y1-y0)*1.05);if(o.y0==null)y0=Math.floor(y0/st)*st;if(o.y1==null)y1=Math.ceil(y1/st)*st;if(y1===y0)y1=y0+st;
 const W=1000,H=o.h||260,X=v=>(v-x0)/(x1-x0)*W,Y=v=>H-(v-y0)/(y1-y0)*H,g=[];for(let v=y0;v<=y1+1e-9;v+=st)g.push(v);
 const xl=o.xt||(v=>new Date(v*1000).toLocaleDateString(LOC(),{month:'numeric',year:'2-digit'}));
 lines.reg[id]={series,x0,x1,y0,y1,H,W,o,X,Y,st};
 return `<div class="lines" id="${id}" data-lines="${id}" style="--h:${H}px${o.lm?`;--lm:${o.lm}px`:''}"><div class="lg0">${g.map(v=>`<span style="bottom:${(v-y0)/(y1-y0)*100}%"><em>${o.yt?o.yt(v):nInt(v)}</em></span>`).join('')}</div><svg viewBox="0 0 ${W} ${H}" preserveAspectRatio="none" class="lsv">${o.zero!=null?`<path d="M0 ${Y(o.zero)}H${W}" stroke="var(--mute)" stroke-dasharray="4 4" vector-effect="non-scaling-stroke"/>`:''}${series.map(s=>`${o.area?`<path d="M${X(s.pts[0][0])} ${Y(o.zero??y0)}${s.pts.map(p=>`L${X(p[0]).toFixed(1)} ${Y(p[1]).toFixed(1)}`).join('')}L${X(s.pts.at(-1)[0])} ${Y(o.zero??y0)}z" fill="${s.c}" opacity=".14"/>`:''}<path d="${s.pts.map((p,i)=>`${i?'L':'M'}${X(p[0]).toFixed(1)} ${Y(p[1]).toFixed(1)}`).join('')}" fill="none" stroke="${s.c}" stroke-width="2" stroke-linejoin="round" vector-effect="non-scaling-stroke"/>`).join('')}</svg><div class="lx" hidden></div><div class="lxl">${[0,.25,.5,.75,1].map(f=>`<span style="left:${f*100}%">${esc(xl(x0+(x1-x0)*f))}</span>`).join('')}</div></div>${series.length>1&&!o.nokey?`<div class="key">${series.map(s=>`<span><i style="background:${s.c}"></i>${esc(s.n)}</span>`).join('')}</div>`:''}`}
lines.reg={};
document.addEventListener('pointermove',e=>{const el=e.target.closest?.('[data-lines]');if(!el){for(const x of document.querySelectorAll('.lx:not([hidden])'))x.hidden=true;return}
 const R=lines.reg[el.dataset.lines],svg=el.querySelector('svg'),r=svg.getBoundingClientRect(),v=R.x0+(e.clientX-r.left)/r.width*(R.x1-R.x0),lx=el.querySelector('.lx');
 let bx=null,bd=Infinity;for(const s of R.series)for(const p of s.pts){const d=Math.abs(p[0]-v);if(d<bd){bd=d;bx=p[0]}}
 const rows=R.series.map(s=>{let b=null,q=Infinity;for(const p of s.pts){const d=Math.abs(p[0]-bx);if(d<q){q=d;b=p}}return [s,b]});
 lx.hidden=false;lx.style.left=(R.X(bx)/10)+'%';lx.innerHTML=rows.map(([s,p])=>`<i style="top:${R.Y(p[1])/R.H*100}%;background:${s.c}"></i>`).join('');
 el.dataset.x=bx;el.dataset.tip=(R.o.tip?R.o.tip(bx,rows):`<h4>${esc(fmtD(bx))}</h4>${rows.map(([s,p])=>`<div class="tr"><i class="sw" style="--c:${s.c}"></i><span>${esc(s.n)}</span><b>${R.o.yt?R.o.yt(p[1]):nInt(p[1])}</b></div>`).join('')}`);tipShow(el,e.clientX,e.clientY)},{passive:true});
const wrTxt=(w,n)=>n?`${Math.round(w/n*100)}%`:'—';
const WINC='var(--win)',LOSEC='var(--lose)';
// both pages need the internet, which may be switched off in Settings
const netNote=x=>x.online||demo?'':`<div class="note row" style="justify-content:space-between"><span>${t('Internet đang tắt trong Cài đặt, nên chưa tải được gì mới.')}</span>${REMOTE?'':`<button type="button" class="btn sm pri" data-neton>${t('Bật')}</button>`}</div>`;
document.addEventListener('click',async e=>{if(!e.target.closest('[data-neton]'))return;if(!await api('/api/config',{...S.config,offline:false}))return;await api('/api/lol/sync');await api('/api/chess/sync');await load();lolFetch();chessFetch()});
// a box that explains what is missing and takes the account name
const syncLine=(st,what)=>st.running?`<span class="sync run"><i></i>${st.total?t('Đang tải {0}: {1}/{2}',what,nInt(st.done),nInt(st.total)):t('Đang kiểm tra…')}</span>`:st.error?`<span class="sync bad">${ico('x')}${esc(st.error)}</span>`:st.at?`<span class="sync">${t('Cập nhật lúc {0}',fmtDT(st.at))}</span>`:'';
