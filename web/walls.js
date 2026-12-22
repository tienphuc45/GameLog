/* ---------- the pictures behind a theme: several per theme, a new one every ten minutes or on the button ---------- */
const WALLT=600000;                                        // ten minutes
const FEST={                                               // GameLog's own 3D scenes (web/pics): what matters in each and how tall it is, in percent
 xmas:[[60,42,44],[72,42,44],[50,45,44],[50,40,44],[42,45,36]],
 tet:[[30,40,44],[40,45,44],[50,45,44],[36,56,34],[47,30,44]]};
const FESTAPP={xmas:'1',tet:'2'};                         // where your own pictures for them are kept
const W0={key:'',list:[],i:0,at:0,timer:0,seq:0,on:null};  // on = the layer that shows now
const recentApp=()=>{if(!S)return '';const l=(S.live||[])[0]?.app;if(l&&S.games.some(g=>g.id===l))return l;return S.games.filter(g=>g.play.last).sort((a,b)=>b.play.last-a.play.last)[0]?.id||''};
const wSet=k=>{try{return new Set(JSON.parse(LS.get(k,'[]')))}catch(e){return new Set()}};
const wMark=w=>(w.o||wBare(w)?'wallin-':'walloff-')+W0.key; // the pictures you took out of the round, and those you took in although they are out at first
const wOut=w=>wSet(wMark(w)).has(w.v)===wMark(w).startsWith('walloff-');
/* A picture that is empty at its sides (white or black stripes) or black for the most part is no background: Steam's points shop has many whose middle or
   sides are left dark for the profile page. The page looks at each one when it is loaded and leaves such a picture out of the round. */
const wBare=w=>!w.c&&wSet('wallbare').has(w.v);
function bare(im){
 const W=96,H=54,c=document.createElement('canvas');c.width=W;c.height=H;const x=c.getContext('2d',{willReadFrequently:true});x.drawImage(im,0,0,W,H);let d;try{d=x.getImageData(0,0,W,H).data}catch(e){return false}
 let dark=0;const flat=[];
 for(let q=0;q<W;q++){let b=0,w=0;for(let y=0;y<H;y++){const i=(y*W+q)*4,m=Math.max(d[i],d[i+1],d[i+2]),n=Math.min(d[i],d[i+1],d[i+2]);if(m<14)b++;if(n>250)w++}dark+=b;flat.push(b>H*.97||w>H*.97)}
 let l=0,r=0;while(l<W&&flat[l])l++;while(r<W-l&&flat[W-1-r])r++;
 return l+r>W*.05||dark>W*H*.42}
const wXY=(v,x,y)=>{const s=LS.get('wallxy-'+v,'');if(!s)return [x,y];const p=s.split(',').map(Number);return p[1]>=0?p:[x,y]}; // the point you chose
const festWalls=k=>FEST[k].map(([x,y,f],i)=>({u:`/pics/${k}${i}.webp`,v:k+i,x,y,f}));
const gameWalls=(app,j)=>j.map((w,i)=>({u:`/api/art?app=${app}&kind=back&i=${i}&v=${w.v}${REMOTE&&!w.m?'&w=1200':w.s?'&s=1':''}`,th:`/api/art?app=${app}&kind=back&i=${i}&v=${w.v}&w=600`,v:w.v,x:w.x,y:w.y,f:w.f,m:w.m,c:w.c,s:w.s,n:w.n,o:w.o})).filter(w=>!(REMOTE&&w.m));
async function setWalls(k,app,again){
 const key=FEST[k]?k:app;if(W0.key===key&&!again)return;W0.key=key;W0.app=FESTAPP[k]||app;clearTimeout(W0.timer);const seq=++W0.seq;
 if(!key){W0.all=W0.list=[];document.querySelectorAll('#scene .wall').forEach(e=>e.remove());W0.on=null;wallBtn();return}
 const own=FEST[k]?festWalls(k):[],mem=LS.get('walls2-'+key,''),make=j=>[...gameWalls(W0.app,j),...own];let L=null;
 if(mem)try{L=make(JSON.parse(mem))}catch(e){}
 const ask=fetch('/api/walls?app='+W0.app,{cache:'no-store'}).then(r=>r.ok?r.json():null).then(j=>{if(!j)return null;const s=JSON.stringify(j);if(s===mem&&L)return null;LS.set('walls2-'+key,s);return make(j)}).catch(()=>null);
 if(L&&!again)ask.then(n=>{if(n&&W0.key===key)wallFresh(n)});else L=await ask||L;
 if(W0.key!==key)return;if(!L?.length)L=own.length?own:[{u:art(app,'hero'),v:'hero',x:50,y:34}];
 let m={i:0,at:0};try{m=JSON.parse(LS.get('wall-'+key,''))||m}catch(e){}
 wallSet(L);W0.i=Math.max(0,m.v?W0.list.findIndex(w=>w.v===m.v):0);W0.at=m.at||Date.now();wallDue();showWall(0,!again)}
function wallSet(L,keep){const cur=W0.list?.[W0.i]?.v,on=L.filter(w=>!wOut(w)),fit=on.filter(w=>!sharpWait(w)); // a small picture waits until it is enlarged (sharp.js)
 if(W0.fitk!==W0.key){W0.fitk=W0.key;W0.wait=fit.length>2}                                 // decided once per theme, so that the round only grows
 let l=W0.wait&&fit.length?fit:on.length?on:L.slice(0,1);if(keep&&!l.some(w=>w.v===cur))l=L.filter(w=>w.v===cur||l.includes(w)); // the one you look at stays in it
 W0.all=L;W0.list=l;W0.i=Math.max(0,l.findIndex(w=>w.v===cur))}
/* the list the page remembered was an old one: the picture that shows may be gone from it or have a better point to aim at */
function wallFresh(n){const v=W0.list[W0.i]?.v;wallSet(n);const w=W0.list[W0.i],e=W0.on?._w;if(w?.v!==v||!e)return showWall(0);const [x,y]=wXY(w.v,w.x,w.y);if(w.f&&(e.x!==x||e.y!==y||e.f!==w.f)){Object.assign(e,{x,y,f:w.f});placeWall()}wallBtn()}
/* is it time for the next one? A picture that was up when the page was closed counts on from there */
const wHold=()=>LS.get('wallhold-'+W0.key,'')==='1'; // this theme keeps the picture until you change it
function wallDue(){if(wHold()){W0.at=Date.now();return false}const n=Math.floor((Date.now()-W0.at)/WALLT);if(n<=0||W0.list.length<2)return false;W0.i=(W0.i+n)%W0.list.length;W0.at+=n*WALLT;return true}
function wallTimer(){clearTimeout(W0.timer);if(W0.list.length>1&&!wHold())W0.timer=setTimeout(()=>{if(document.hidden)return wallTimer();if(wallDue())showWall(0);else wallTimer()},Math.max(1000,W0.at+WALLT-Date.now()+50))}
document.addEventListener('visibilitychange',()=>{if(!document.hidden&&W0.key&&wallDue())showWall(0)});
const nextWall=(d=1)=>{if(W0.list.length<2)return;W0.i=(W0.i+d+W0.list.length)%W0.list.length;W0.at=Date.now();showWall(0)}; // the ten minutes start again
const calm=matchMedia('(prefers-reduced-motion:reduce)');
async function showWall(tries,first){
 const w=W0.list[W0.i],seq=++W0.seq,key=W0.key;if(!w)return;LS.set('wall-'+key,JSON.stringify({i:W0.i,v:w.v,at:W0.at}));wallTimer();wallBtn(true);
 const el=document.createElement('div');el.className='wall';let ok=true,iw,ih;
 if(w.m){const v=document.createElement('video');v.muted=v.loop=v.playsInline=true;v.disablePictureInPicture=true;v.preload='auto';v.src=w.u;ok=await new Promise(r=>{v.onloadeddata=()=>r(true);v.onerror=()=>r(false);setTimeout(()=>r(v.readyState>1),45000)});iw=v.videoWidth;ih=v.videoHeight;el.append(v)}
 else{const im=new Image();im.src=w.u;try{await im.decode()}catch(e){ok=im.naturalWidth>0}iw=im.naturalWidth;ih=im.naturalHeight;const d=document.createElement('i');d.style.backgroundImage=`url("${w.u}")`;el._im=im;el.append(d);if(ok&&!w.f&&!w.c&&iw)Object.assign(w,(([x,y])=>({x:x*100,y:Math.min(y,.45)*100}))(lookAt(im)))}
 if(seq!==W0.seq)return;wallBtn();
 if(ok&&iw&&!w.c&&!w.seen&&w.u.startsWith('/api/art')){w.seen=true;const s=wSet('wallbare');if(!s.has(w.v)&&bare(el._im||el.lastChild)){s.add(w.v);LS.set('wallbare',JSON.stringify([...s]));if(W0.list.length>1&&tries<9){const i=W0.i;wallSet(W0.all);W0.i=i%W0.list.length;return showWall(tries,first)}}}
 if(!ok||!iw){if(tries<3&&W0.list.length>1){W0.i=(W0.i+1)%W0.list.length;showWall(tries+1,first)}return}
 const old=[...document.querySelectorAll('#scene .wall')],[x,y]=wXY(w.v,w.x,w.y);el._v=w.v;el._w={iw,ih,x,y,f:w.f||(iw/ih>2.4?62:36)};
 const hz=document.createElement('canvas');hz.className='haze';el.prepend(hz);$('#scene').append(el);W0.on=el;placeWall();wallRun();if($('#wman'))wallMan();sharpSoon();
 if(first&&!old.length){el.classList.add('in');return}
 el.getBoundingClientRect();requestAnimationFrame(()=>el.classList.add('in'));setTimeout(()=>old.forEach(e=>e.remove()),1700)}
/* behind the sharp picture lies a tiny, soft copy whose edges run on to the window's edges, for the places the picture does not reach */
function haze(c,src,L,T,w,h,W,H){const k=64/W,x=c.getContext('2d'),iw=src.naturalWidth||src.videoWidth,ih=src.naturalHeight||src.videoHeight;c.width=64;c.height=Math.max(8,Math.round(H*k));
 const l=L*k,t=T*k,ww=w*k,hh=h*k,e=(sx,sw,dx,dw)=>{if(dw<=0)return;x.drawImage(src,sx,0,sw,ih,dx,t,dw,hh);x.drawImage(src,sx,ih*.95,sw,ih*.05,dx,t+hh-.5,dw,Math.max(0,c.height-t-hh)+1)};
 try{x.filter='blur(1.6px)';e(0,iw*.04,-3,l+3.5);e(iw*.96,iw*.04,l+ww-.5,64-l-ww+4);e(0,iw,l,ww)}catch(z){}}
/* Where the picture goes. The face (or whatever matters in it, w.x w.y, w.f tall) has to be seen: in the open part of the page's head, between the figures and the
   buttons and above the content, or beside the content on a wide screen. All sizes and places are tried on a coarse grid, and the one that hides the least wins:
   small figures come closer, close-ups step back until the whole face fits. A picture that does not reach an edge of the window melts into its haze there. */
const boxes=()=>{const y0=scrollY,out=[],add=(e,k,p=0)=>{const r=e?.getBoundingClientRect();if(r&&r.width&&r.height)out.push([r.left-p,r.top+y0-p,r.right+p,r.bottom+y0+p,k])};
 const wrap=$('#top .wrap');if(!wrap)return out;for(const e of [$('#top h1'),$('#sub')]){if(!e)continue;const g=document.createRange();g.selectNodeContents(e);add(g,.75,8)}
 for(const e of $('#figs').children)add(e,.7);for(const e of $('#top .hright .row')?.children||[])add(e,.8);add($('#sticker'),.5);add($('.tabs'),.8);
 const s=[...document.querySelectorAll('main .wrap>section')].find(e=>e.offsetHeight);if(s){const r=s.getBoundingClientRect();out.push([r.left,r.top+y0,r.right,1e5,1])}
 return out};
function placeWall(){
 const el=W0.on,d=el?._w;if(!d)return;const W=innerWidth,H=$('#scene').clientHeight||innerHeight,cover=Math.max(W/d.iw,H/d.ih),B=boxes(),pan=B.at(-1)?.[4]===1?B.at(-1)[1]:H*.35,dpr=devicePixelRatio||1;
 const hid=(x0,y0,x1,y1)=>{const A=(x1-x0)*(y1-y0);let q=A-Math.max(0,Math.min(x1,W)-Math.max(x0,0))*Math.max(0,Math.min(y1,H)-Math.max(y0,0));for(const b of B){const w=Math.min(x1,b[2])-Math.max(x0,b[0]),h=Math.min(y1,b[3])-Math.max(y0,b[1]);if(w>0&&h>0)q+=w*h*b[4]}return Math.min(1,q/A)};
 let best=null,bc=1e9;const top=Math.max(cover*1.02,Math.min(cover*1.9,2.35/dpr)),low=W>900?cover*.58:cover;
 for(let i=0;i<=22;i++){const s=low+(top-low)*i/22,w=d.iw*s,h=d.ih*s,fh=d.f/100*h,fw=fh*.82,k=s/cover,c0=.55*Math.abs(Math.log(fh/(Math.min(pan,H)*.72)))+(k<1?2.3*(1-k):.4*(k-1));
  if(c0>=bc)continue;
  const wide=w>=W-1;
  for(let a=wide?-12:0;a<=(wide?40:6);a++){const off=wide?a<0?-a/12*.4:a>28?(a-28)/12*.4:0:Math.abs(Math.ceil(a/2)*.12)*(w-W)/W*-1,L=wide?(a<0?off*W:a>28?W-w-off*W:(W-w)*a/28):(W-w)*(.5+(a%2?-1:1)*Math.ceil(a/2)*.12),cx=L+d.x/100*w;
   for(let b=0;b<=30;b++){const lo=-Math.max(h-H,.5*h),T=lo*b/30,cy=T+d.y/100*h,gap=Math.max(0,H-(T+h))/H,c=c0+7*hid(cx-fw/2,cy-fh/2,cx+fw/2,cy+fh/2)+.7*hid(cx-fw*.8,cy+fh/2,cx+fw*.8,cy+fh*1.5)+gap+(wide?2.6*Math.abs(cx-W/2)/W+3*off:2.4*off+1*Math.abs(cx-W/2)/W);
    if(c<bc){bc=c;best=[L,T,w,h]}}}}
 const [L,T,w,h]=best,e=el.lastChild,lf=L>1,rt=L+w<W-1,bot=T+h<H-1,f=x=>x.toFixed(1)+'px',m=[];
 if(lf||rt)m.push(`linear-gradient(90deg,${lf?'transparent':'#000'},#000 ${f(Math.min(w*.18,320))} calc(100% - ${f(Math.min(w*.18,320))}),${rt?'transparent':'#000'})`);if(bot)m.push(`linear-gradient(0deg,transparent,#000 ${f(Math.min(h*.3,320))})`);
 Object.assign(e.style,{width:f(w),height:f(h),left:f(L),top:f(T),transformOrigin:`${d.x}% ${d.y}%`,maskImage:m.join(',')||'none',maskComposite:'intersect'});
 if(lf||rt||bot)haze(el.firstChild,el._im||e,L,T,w,h,W,H);el.firstChild.hidden=!(lf||rt||bot);
 el._at={x:L+d.x/100*w,y:T+d.y/100*h,fh:d.f/100*h,cost:bc,s:w/d.iw/cover};
 const z=$('#figs')?.getBoundingClientRect(),z1=z?Math.max(z.left+300,...[...$('#figs').children].map(q=>q.getBoundingClientRect().right)):W*.4;$('#top').style.setProperty('--hl',f(z?.left||0));$('#top').style.setProperty('--hr',f(z1))}
/* videos and the slow drift of the pictures stand still while you are in another window, so a running game keeps the graphics card */
function wallRun(){const go=!document.hidden&&document.hasFocus()&&!calm.matches;document.body.classList.toggle('still',!go);for(const v of document.querySelectorAll('#scene video'))go?v.play().catch(()=>{}):v.pause();if(go)sharpSoon(3000)}
for(const e of ['focus','blur'])addEventListener(e,wallRun);document.addEventListener('visibilitychange',wallRun);
addEventListener('resize',()=>{cancelAnimationFrame(placeWall.r);placeWall.r=requestAnimationFrame(placeWall)});document.fonts?.addEventListener?.('loadingdone',()=>placeWall()); // the figures are wider or narrower in the theme's own letters
function wallBtn(busy){const b=$('#wallbtn');if(!b)return;const n=W0.list?.length||0;b.hidden=n<2;b.classList.toggle('busy',!!busy);const s=t('Đổi hình nền')+(n>1?` (${W0.i+1}/${n})`:'');b.title=s;b.setAttribute('aria-label',s)}
document.addEventListener('click',e=>{if(e.target.closest?.('#wallbtn'))nextWall()});

/* the pictures of the theme in use, in the Theme window: show one, take it out of the round, choose the point to keep in view, add your own */
function wallMan(){
 const el=$('#wman');if(!el)return;if(!W0.key){el.innerHTML='';return}
 const cur=W0.list[W0.i]?.v;
 el.innerHTML=`<div class="row wmh"><h3>${t('Hình nền của theme này')}</h3><label class="ck wck"><input type="checkbox" id="wauto"${wHold()?'':' checked'}>${t('Tự đổi mỗi 10 phút')}</label><span class="muted small">${t('Bấm vào hình để xem ngay.')}</span><span style="flex:1"></span>${REMOTE?'':`<label class="btn sm">${ico('wall')}${t('Thêm hình hoặc video')}<input type="file" id="wadd" accept="image/jpeg,image/png,image/webp,video/mp4,video/webm" multiple hidden></label>`}</div>
 <div class="wgrid2">${W0.all.map(w=>{const [x,y]=wXY(w.v,w.x,w.y);return `<div class="wc${w.v===cur?' on':''}${wOut(w)?' off':''}" data-w="${esc(w.v)}"><button type="button" class="wth" data-wshow aria-label="${t('Xem hình này')}">${w.m?`<video muted loop playsinline preload="metadata" src="${w.u}#t=0.1"></video><em>${t('động')}</em>`:`<img src="${w.th||w.u}" alt="" loading="lazy">`}<u style="left:${x}%;top:${y}%"></u></button><span class="wcb"><button type="button" data-wtoggle title="${wOut(w)?t('Cho vào vòng xoay'):t('Bỏ khỏi vòng xoay')}" aria-pressed="${!wOut(w)}">${ico('eye')}</button><button type="button" data-waim title="${t('Chọn điểm luôn nhìn thấy, ví dụ khuôn mặt')}">${ico('aim')}</button>${w.c&&!REMOTE?`<button type="button" data-wdel title="${t('Xoá')}">${ico('x')}</button>`:''}</span></div>`}).join('')}</div>`}
document.addEventListener('change',async e=>{if(e.target.id==='wauto'){LS.set('wallhold-'+W0.key,e.target.checked?'':'1');W0.at=Date.now();wallTimer();return}if(e.target.id!=='wadd')return;const fs=[...e.target.files];if(!fs.length)return;let n=0;
 for(const f of fs){toast(t('Đang thêm {0}',f.name));try{const r=await (await fetch('/api/walls/add?app='+W0.app,{method:'POST',headers:{'Content-Type':'application/octet-stream'},body:f})).json();if(r.ok)n++;else toast(r.error)}catch(x){toast(t('Có lỗi'))}}
 if(n){await wallAgain();toast(t('Đã thêm {0} hình',n))}});
async function wallAgain(){const k=themeKey();await setWalls(FEST[k]?k:'',FEST[k]?'':W0.key,true);wallMan()}
document.addEventListener('click',async e=>{const c=e.target.closest?.('.wc');if(!c)return;const v=c.dataset.w,w=W0.all.find(x=>x.v===v),b=e.target.closest('button');if(!w||!b)return;
 if('wshow' in b.dataset){
  if(c.classList.contains('aim')){const r=b.getBoundingClientRect(),x=((e.clientX-r.left)/r.width*100).toFixed(1),y=((e.clientY-r.top)/r.height*100).toFixed(1);LS.set('wallxy-'+v,x+','+y);c.classList.remove('aim')}
  let i=W0.list.indexOf(w);if(i<0){W0.list=[...W0.list,w];i=W0.list.length-1}W0.i=i;W0.at=Date.now();showWall(3)}
 if('waim' in b.dataset){for(const o of document.querySelectorAll('.wc.aim'))if(o!==c)o.classList.remove('aim');if(c.classList.toggle('aim'))toast(t('Bấm vào khuôn mặt trên hình nhỏ'))}
 if('wtoggle' in b.dataset){const k=wMark(w),s=wSet(k);s.has(v)?s.delete(v):s.add(v);LS.set(k,JSON.stringify([...s]));wallSet(W0.all,v!==W0.list[W0.i]?.v);wallTimer();wallBtn();if(w.v!==W0.list[W0.i]?.v&&W0.on)showWall(0);wallMan()}
 if('wdel' in b.dataset){const r=await api(`/api/walls/remove?app=${W0.app}&c=${encodeURIComponent(w.c)}`);if(r)await wallAgain()}});
document.addEventListener('pointerover',e=>{const v=e.target.closest?.('.wth')?.querySelector('video');if(v&&v.paused){v.play().catch(()=>{});v.closest('.wth').addEventListener('pointerleave',()=>v.pause(),{once:true})}});
