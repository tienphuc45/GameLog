/* ---------- things move from what they were to what they are ----------
   put() calls moveSnap before it replaces a part of the page and movePlay after. Bars grow or shrink from their old length, figures count, rows and
   panels slide to their new place, new ones rise in, and a line chart slides from the old stretch of time and scale to the new one. Opening a tab
   brings its parts in one after the other. Nothing moves when a refresh brought the same numbers, nor for people who asked their system for less motion. */
const MOVES=[['.cb i','height'],['.hr .ht i','width'],['.qtab i','width'],['.hbars i','height'],['.rows .r i','width'],['.pda i','width'],['.pga i','width'],['.ytop .nt i','width'],['.lpb i','width'],['.pbar i','width'],['.sb0 i','flexGrow'],['.meter i','width'],['.mini i','height']];
const EASE='cubic-bezier(.22,.9,.3,1)',COUNT='.tl b,.fg b,.fig b,.yfigs b,.ybig b,.daytot b,.ydt,.hr .hv,.ytop .hh';
const moveOK=()=>!matchMedia('(prefers-reduced-motion:reduce)').matches&&!document.hidden;
const moveKey=(e,i,n)=>{const p=e.closest('.pn,.ysec,.ptop,.framed');return (p?.querySelector('h3')?.textContent||p?.className||'')+'|'+n+'|'+i};
function moveEach(root,sel,f){const c={};let k=0;for(const e of root.querySelectorAll(sel)){if(++k>420)break;const p=e.closest('.pn,.ysec,.ptop,.framed')||root,t=p._mk||(p._mk=Math.random().toString(36).slice(2));c[t]=(c[t]||0)+1;f(e,moveKey(e,c[t],sel))}}
const seen=(e,m=60)=>{const r=e.getBoundingClientRect();return r.width>0&&r.bottom>-m&&r.top<innerHeight+m?r:null};
/* what a row or panel is about, so that it is found again after the change */
const FLIP='.pn,.ysec,.hr>div,.ctab tbody tr,.ytop>li,.gi,.shelf .tile,.gs,.pgs>.pg,.ctop>.cc,.mrow,.mdet,.grow,.titles>div,.augs>.aug,.sa,.sb,.sc,.rcard,.plog>li,.ylog>li,.ach2,.shead,.pmore';
const flipId=e=>{const d=e.dataset,q=d.champ||d.g||d.lm||d.cg||d.rapp||d.ach||d.day||e.querySelector(':scope [data-g],:scope [data-champ]')?.dataset.g;return e.className.split(' ')[0]+'|'+(e.parentElement.closest('.pn,.ysec')?.querySelector('h3')?.textContent||'')+'|'+(q||(e.querySelector('h3,.hl,b')||e).textContent.trim().slice(0,48))};
const pressed=root=>[...root.querySelectorAll('.seg')].map(g=>{const b=g.querySelector('[aria-pressed=true]');return b&&b.offsetWidth?{l:b.offsetLeft,t:b.offsetTop,w:b.offsetWidth,h:b.offsetHeight,k:b.textContent+(b.title||'')}:null});
function moveSnap(root){if(!root.firstChild||!moveOK())return null;const m=new Map();
 for(const [sel,p] of MOVES)moveEach(root,sel,(e,k)=>m.set(k,e.style[p]||'0%'));
 moveEach(root,COUNT,(e,k)=>m.set(k,e.textContent));
 for(const e of root.querySelectorAll('[data-lines]'))m.set('L'+e.id,lines.old?.[e.id]);
 m.set('seg',pressed(root));m.set('l20',[...root.querySelectorAll('.last20')].map(e=>[...e.children].map(x=>x.className)));m.set('grids',[...root.querySelectorAll('.wgrid,.hg')].map(e=>e.textContent.length+e.innerHTML.length));
 const o=root.getBoundingClientRect(),F=new Map();let n=0;for(const e of root.querySelectorAll(FLIP)){if(++n>420)break;const r=seen(e,500);if(r){const k=flipId(e);if(!F.has(k))F.set(k,[r.left-o.left,r.top-o.top])}}m.set('F',F);
 return m}
/* a light that runs from the old button to the new one */
function glide(box,a,b){if(!a||!b||!moveOK()||Math.abs(a.l-b.l)+Math.abs(a.t-b.t)<4)return;const g=document.createElement('i');g.className='gld';g.setAttribute('aria-hidden','true');Object.assign(g.style,{left:b.l+'px',top:b.t+'px',width:b.w+'px',height:b.h+'px'});if(getComputedStyle(box).position==='static')box.style.position='relative';box.append(g);
 g.animate([{transform:`translate(${a.l-b.l}px,${a.t-b.t}px) scale(${a.w/b.w},${a.h/b.h})`,opacity:.85},{transform:'none',opacity:.7,offset:.7},{transform:'none',opacity:0}],{duration:460,easing:EASE}).finished.catch(()=>{}).then(()=>g.remove())}
const wipe=(e,ms=700)=>e.animate([{clipPath:'inset(-8px 100% -8px 0)'},{clipPath:'inset(-8px -8px -8px 0)'}],{duration:ms,easing:'cubic-bezier(.4,.1,.2,1)'});
/* the parts of a page rise in one after the other */
const PARTS='.framed,.pn,.ysec,.card,.tile,.gs,.shead,.rcard,.pg,.pt1,.sheet,.ih,.pfil,.mrow,.grow,.yhero,.ghero,.grid4>*,.fold,.setupbox,.sa,.sb,.sc,.dhead,#cal,#bars,.gi,.hbars,.calhead';
function enter(root,dx=0){if(!root||!moveOK()||performance.now()-(root._ent||-1e4)<150)return;root._ent=performance.now();let n=0;
 for(const e of root.querySelectorAll(PARTS)){if(n>44)break;if(e.parentElement.closest('.pn,.card,.sheet,.yhero,.framed')||e.parentElement.closest('.fold')||!seen(e))continue;const i=n++;
  e.animate([{opacity:0,transform:`translate(${dx}px,14px)`},{opacity:1,transform:'none'}],{duration:440,delay:Math.min(i*24,380),easing:EASE,fill:'backwards'})}
 if(!n)root.animate([{opacity:0,transform:`translate(${dx}px,14px)`},{opacity:1,transform:'none'}],{duration:380,easing:EASE});
 grow(root);for(const e of root.querySelectorAll('.wgrid,.hg,.lsv'))if(seen(e))wipe(e,900)}
/* every bar in view from nothing to its length */
function grow(root){for(const [sel,p] of MOVES){let i=0;for(const e of root.querySelectorAll(sel)){if(i>260)break;if(!seen(e.parentElement))continue;const b=e.style[p];if(!b||parseFloat(b)===0)continue;e.animate([{[p]:p==='flexGrow'?'1':'0%'},{[p]:b}],{duration:640,delay:Math.min(i++*9,240),easing:EASE,fill:'backwards'})}}}
const NUM=/^(\D*?)(\d[\d.,]*)(.*)$/s;
const readNum=s=>{const m=NUM.exec(s);if(!m)return null;const de=LANG==='en',x=m[2].replace(de?/,/g:/\./g,'').replace(',','.'),v=parseFloat(x);if(!isFinite(v)||/\d/.test(m[3]))return null;return{a:m[1],v,z:m[3],d:(x.split('.')[1]||'').length}};
function movePlay(root,was){
 for(const e of root.querySelectorAll('[data-lines]')){const now=lines.reg[e.id];if(was&&was.get('L'+e.id)&&now)moveLines(e,was.get('L'+e.id),now);(lines.old=lines.old||{})[e.id]=now}
 if(!moveOK()||(!was&&root._moved))return;const first=!was;root._moved=true;
 if(first){if(root.id?.startsWith('v-'))enter(root);else grow(root);return}
 for(const [sel,p] of MOVES)moveEach(root,sel,(e,k)=>{const b=e.style[p]||'0%',a=was.get(k)??(p==='flexGrow'?'0':'0%');if(a===b||!seen(e.parentElement))return;e.animate([{[p]:a},{[p]:b}],{duration:520,easing:'cubic-bezier(.25,.8,.25,1)'})});
 const now=pressed(root);(was.get('seg')||[]).forEach((a,i)=>{const b=now[i];if(a&&b&&a.k!==b.k)glide(root.querySelectorAll('.seg')[i],a,b)});
 [...root.querySelectorAll('.last20')].forEach((e,j)=>{const o=was.get('l20')[j]||[];[...e.children].forEach((x,i)=>{if(x.className!==o[i])x.animate([{transform:'scaleY(0)',opacity:.3},{transform:'none',opacity:1}],{duration:320,delay:i*16,easing:EASE,fill:'backwards'})})});
 [...root.querySelectorAll('.wgrid,.hg')].forEach((e,j)=>{if(was.get('grids')[j]!==e.textContent.length+e.innerHTML.length&&seen(e))wipe(e)});
 flip(root,was.get('F'));
 moveEach(root,COUNT,(e,k)=>{const o=was.get(k),n=e.textContent;if(!o||o===n||e.childElementCount)return;const A=readNum(o),B=readNum(n);if(!A||!B||A.z!==B.z||A.a!==B.a){e.animate([{transform:'translateY(9px)',opacity:.2},{transform:'none',opacity:1}],{duration:300,easing:EASE});return}const f=new Intl.NumberFormat(LOC(),{minimumFractionDigits:B.d,maximumFractionDigits:B.d}),t0=performance.now();
  const step=t=>{if(!e.isConnected)return;const q=Math.min(1,(t-t0)/480),z=1-(1-q)**3;if(q<1){e.textContent=B.a+f.format(A.v+(B.v-A.v)*z)+B.z;requestAnimationFrame(step)}else e.textContent=n};requestAnimationFrame(step)})}
/* rows and panels go from where they were to where they are; what is new rises in. A row inside a panel that moves counts only its own way */
function flip(root,F){if(!F)return;const o=root.getBoundingClientRect(),todo=[],done=new Map(),used=new Set();let n=0;
 for(const e of root.querySelectorAll(FLIP)){if(++n>420)break;const r=seen(e,200);if(!r)continue;const k=flipId(e),a=used.has(k)?null:F.get(k);used.add(k);todo.push([e,a?[a[0]-(r.left-o.left),a[1]-(r.top-o.top)]:null])}
 let fresh=0;for(const [e,d] of todo){const up=e.parentElement.closest(FLIP.split(',')[0]),p=done.get(up);if(!d){if(p===null)continue;done.set(e,null);if(fresh>40)continue;e.animate([{opacity:0,transform:'translateY(12px)'},{opacity:1,transform:'none'}],{duration:360,delay:Math.min(fresh++*20,260),easing:EASE,fill:'backwards'});continue}
  done.set(e,d);const x=d[0]-(p?.[0]||0),y=d[1]-(p?.[1]||0);if(Math.abs(x)+Math.abs(y)<2)continue;if(Math.abs(x)+Math.abs(y)>1600){e.animate([{opacity:.2},{opacity:1}],{duration:300});continue}
  e.animate([{transform:`translate(${x}px,${y}px)`},{transform:'none'}],{duration:460,easing:EASE})}}
/* the chart: both states drawn in one moving window. A line that is in both keeps its longer set of points, so it only slides and stretches */
function moveLines(el,A,B){
 const same=A.x0===B.x0&&A.x1===B.x1&&A.y0===B.y0&&A.y1===B.y1&&A.series.length===B.series.length&&A.series.every((s,i)=>s.pts.length===B.series[i].pts.length&&(s.k||s.n)===(B.series[i].k||B.series[i].n));
 if(same||!moveOK()||A.o.area!==B.o.area||B.o.zero!=null&&B.o.tip)return;
 const svg=el.querySelector('svg'),end=svg.innerHTML,W=B.W,H=B.H,key=s=>s.k||s.n,all=new Map();for(const s of A.series)all.set(key(s),[s,null]);for(const s of B.series)all.set(key(s),[all.get(key(s))?.[0]||null,s]);
 const L=[...all.values()].map(([a,b])=>({pts:a&&b?(a.pts.length>b.pts.length?a.pts:b.pts):(a||b).pts,c:(b||a).c,o:a&&b?()=>1:b?q=>q:q=>1-q}));
 svg.innerHTML=L.map(s=>`<path fill="none" stroke="${s.c}" stroke-width="2" stroke-linejoin="round" vector-effect="non-scaling-stroke"/>`).join('');const ps=[...svg.children],grid=[...el.querySelectorAll('.lg0 span')],xl=el.querySelector('.lxl'),t0=performance.now(),ms=720;
 const gv=grid.map((_,i)=>B.y0+i*B.st);
 const step=t=>{if(!el.isConnected)return;const q=Math.min(1,(t-t0)/ms),z=q<.5?4*q*q*q:1-(-2*q+2)**3/2,m=(a,b)=>a+(b-a)*z,x0=m(A.x0,B.x0),x1=m(A.x1,B.x1),y0=m(A.y0,B.y0),y1=m(A.y1,B.y1);
  L.forEach((s,i)=>{let d='';for(let j=0;j<s.pts.length;j++){const p=s.pts[j];d+=(j?'L':'M')+((p[0]-x0)/(x1-x0)*W).toFixed(1)+' '+(H-(p[1]-y0)/(y1-y0)*H).toFixed(1)}ps[i].setAttribute('d',d);ps[i].setAttribute('opacity',s.o(z).toFixed(3))});
  grid.forEach((g,i)=>{const f=(gv[i]-y0)/(y1-y0);g.style.bottom=(f*100)+'%';g.style.opacity=f<-.02||f>1.02?0:z});if(xl)xl.style.opacity=z;
  if(q<1)requestAnimationFrame(step);else{svg.innerHTML=end;grid.forEach((g,i)=>{g.style.bottom=((gv[i]-B.y0)/(B.y1-B.y0)*100)+'%';g.style.opacity=''});if(xl)xl.style.opacity=''}};
 step(t0)}
