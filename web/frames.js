/* ---------- ornamental frames around the profile cards: one per theme (GameLog's own 3D renders), and the game's own for a League rank ---------- */
const TIERKEY=r=>r?.tier?.toLowerCase()||'iron';
const frameTheme=()=>{const k=themeKey();if(k==='auto')return matchMedia('(prefers-color-scheme:light)').matches?'light':'dark';return THEMES[k]?k:'dark'};
/* the frames to choose from, all in the colours of the theme: four modelled in 3D, three drawn in lines, or none */
const FRS={relief:['Tinh thể','t'],armour:['Giáp thép','a'],wings:['Đôi cánh','w'],royal:['Hoa văn','h'],line:['Nét mảnh'],glow:['Hào quang'],hud:['Công nghệ'],none:['Không khung']};
const frameStyle=()=>{const s=LS.get('frstyle','relief');return FRS[s]?s:'relief'};
const frame=(f,k)=>`<div class="frm" aria-hidden="true" style="--fx:url(/pics/f-${f}-${k}-b.webp);--fy:url(/pics/f-${f}-${k}-m.webp)"><i class="a"></i><i class="b"></i></div>`;
/* inside a theme's frame: a fine engraved line with small signs of that theme, and a thin light along the rail */
const FS_={
 star:'<path d="M12 1l2.300 8.700L23 12l-8.700 2.300L12 23l-2.300-8.700L1 12l8.700-2.300z"/>',moon:'<path d="M15.500 2.500a10 10 0 1 0 6 13.500A8.200 8.200 0 0 1 15.500 2.500z"/>',full:'<circle cx="12" cy="12" r="7"/>',half:'<path d="M12 3a9 9 0 0 1 0 18z"/>',ring:'<circle cx="12" cy="12" r="7.500" fill="none" stroke="currentColor" stroke-width="2"/><circle cx="12" cy="12" r="2.600"/>',
 sun:`<circle cx="12" cy="12" r="4.600"/><path d="${[...Array(12)].map((_,i)=>{const a=i*Math.PI/6,r=i%2?9:11.500;return `M${(12+7*Math.cos(a)).toFixed(2)} ${(12+7*Math.sin(a)).toFixed(2)}L${(12+r*Math.cos(a)).toFixed(2)} ${(12+r*Math.sin(a)).toFixed(2)}`}).join('')}" stroke="currentColor" stroke-width="1.500" stroke-linecap="round"/>`,
 dia:'<path d="M12 3l6 9-6 9-6-9z"/>',tick:'<path d="M3 6h7L8 9H3zM21 18h-7l2-3h5zM12 8.500l3.500 3.500-3.500 3.500L8.500 12z"/>',west:'<path d="M12 1.500l3 7.300 7.800.500-6 5 2 7.700L12 17.800 5.200 22l2-7.700-6-5L9 8.800z"/>',
 helios:`<circle cx="12" cy="12" r="2.600"/><path d="${[...Array(8)].map((_,i)=>{const a=i*Math.PI/4,p=(r,b)=>`${(12+r*Math.cos(a+b)).toFixed(2)} ${(12+r*Math.sin(a+b)).toFixed(2)}`;return `M${p(4,-.340)}L${p(i%2?8.500:11.500,0)}L${p(4,.340)}z`}).join('')}"/>`,key:'<path d="M3 19V5h18v14H9v-8h6v4" fill="none" stroke="currentColor" stroke-width="2.200"/>',
 fan:'<path d="M12 21L3 7M12 21L7.300 4.500M12 21V3M12 21l4.700-16.500M12 21l9-14" stroke="currentColor" stroke-width="1.500" fill="none"/><path d="M3 7a12 12 0 0 1 18 0" stroke="currentColor" stroke-width="1.800" fill="none"/>',petal:'<path d="M5 19C4 11 9 5 19 5c1 9-5 15-14 14z"/>',
 flake:`<path d="${[...Array(6)].map((_,i)=>{const a=i*Math.PI/3,p=(r,b)=>`${(12+r*Math.cos(a+b)).toFixed(2)} ${(12+r*Math.sin(a+b)).toFixed(2)}`;return `M12 12L${p(10.500,0)}M${p(9.200,.300)}L${p(6.200,0)}L${p(9.200,-.300)}`}).join('')}" stroke="currentColor" stroke-width="1.700" stroke-linecap="round" fill="none"/>`,
 bloom:[...Array(5)].map((_,i)=>{const a=(i*72-90)*Math.PI/180;return `<circle cx="${(12+5.600*Math.cos(a)).toFixed(2)}" cy="${(12+5.600*Math.sin(a)).toFixed(2)}" r="4.300"/>`}).join('')+'<circle cx="12" cy="12" r="2" fill="#0008"/>'};
const FINE={dark:['half','moon','star'],light:['dia','sun','star'],ff7:['full','ring','dia'],sblade:['dia','tick','dia'],acod:['key','helios','dia'],e33:['petal','fan','star'],rdr2:['dia','west','star'],xmas:['star','flake','full'],tet:['full','bloom','dia']};
const fine=k=>{const [a,m,s]=FINE[k]||FINE.dark,g=(n,c)=>`<svg viewBox="0 0 24 24" class="${c}">${FS_[n]}</svg>`,seq=`<u></u><b></b>${g(s,'z1')}<b></b>${g(a,'z2 rv')}${g(m,'z3')}${g(a,'z2')}<b></b>${g(s,'z1')}<b></b><u class="rv"></u>`;
 return `<div class="fine" data-k="${k}" aria-hidden="true">${['tl','tr','bl','br','vl','vr'].map(c=>`<span class="f${c}">${seq}</span>`).join('')}</div>`};
/* The League frames by rank are the game's own: the ranked borders of the loading screen, fetched like the other League pictures (loluiart.go).
   They stand upright there, so the pieces are laid around a wide card in their own size: corners and crown untouched, only the plain rails between them get longer.
   Measures in pixels of the picture: width, height, from its edge to the middle of the rail (sides, top, bottom), width of a top corner */
const LFR={iron:[412,738,8.5,13,7,50],bronze:[408,740,6.5,15.5,7,50],silver:[408,741,6.5,17,7,50],gold:[408,742,6.5,17.5,7,50],platinum:[422,744,14,21,7,50],emerald:[422,745,14,22,8,50],diamond:[426,745,16,22,7,50],master:[438,743,22,20,7,58],grandmaster:[438,746,22,20,7,58],challenger:[446,759,26,21,20,58]};
const lolRankFrame=t=>{const [W,H,ox,oy,ob,c]=LFR[t]||LFR.iron,u=`/api/lol/img?k=ui&id=frame${t}`;
 return `<div class="lfr" aria-hidden="true" style="--W:${W};--H:${H};--ox:${ox};--oy:${oy};--ob:${ob};--c:${c};--f:url('${u}')">${['tl','t1','tc','t2','tr','wl','wr','bl','bc','br'].map(k=>`<i class="q${k}"></i>`).join('')}<img src="${u}" alt="" hidden data-lfck></div>`};
document.addEventListener('error',e=>{if(e.target.dataset&&'lfck' in e.target.dataset)e.target.closest('.framed').outerHTML=framed(e.target.closest('.framed').firstElementChild.outerHTML,'t-'+frameTheme())},true); // not fetched yet and no internet: the theme's frame
/* the drawn ones */
const frLine=k=>{const [a,m,z]=FINE[k]||FINE.dark,g=(n,c)=>`<svg viewBox="0 0 24 24" class="${c}">${FS_[n]}</svg>`,
 bar=(c,big)=>`<span class="lx${c}"><u></u><b></b>${g(z,'z1')}<b></b>${g(a,'z2 rv')}${big?g(m,'z4'):g(m,'z3')}${g(a,'z2')}<b></b>${g(z,'z1')}<b></b><u></u></span>`,
 cor=['a','b','c','d'].map(c=>`<svg class="lc${c}" viewBox="0 0 90 90" fill="none" stroke="currentColor"><path d="M90 4H46A42 42 0 0 1 4 46V90" stroke-width="2" vector-effect="non-scaling-stroke"/><path d="M90 12H53A41 41 0 0 1 12 53V90" vector-effect="non-scaling-stroke"/><path d="M34 4A30 30 0 0 1 4 34" stroke-dasharray="1.500 5" stroke-width="2" stroke-linecap="round"/><g transform="translate(5 5) scale(.8)" fill="currentColor" stroke="none">${FS_[z]}</g></svg>`).join('');
 return `<div class="frl" data-k="${k}" aria-hidden="true">${bar('t',1)}${bar('b')}${bar('l')}${bar('r')}${cor}</div>`};
const frGlow=k=>{const [,m]=FINE[k]||FINE.dark;return `<div class="frg" data-k="${k}" aria-hidden="true"><i class="run"></i><i class="fl1"></i><i class="fl2"></i><svg viewBox="0 0 24 24">${FS_[m]}</svg>${['a','b','c','d'].map(c=>`<u class="g${c}"></u>`).join('')}</div>`};
const frHud=k=>{const c=n=>`<svg class="hk${n}" viewBox="0 0 220 120" fill="none"><path d="M2 118V42L42 2H218" stroke="currentColor" stroke-width="2"/><path d="M10 84V46L46 10H120" stroke="currentColor" stroke-width="7"/><path d="M130 10h14M150 10h8M164 10h4" stroke="currentColor" stroke-width="7"/><path d="M22 118V56L56 22H190" stroke="currentColor" opacity=".45"/><path d="M2 30V14L14 2H30z" fill="currentColor"/></svg>`;
 return `<div class="frh" data-k="${k}" aria-hidden="true">${['a','b','c','d'].map(c).join('')}<span class="hx"><svg viewBox="0 0 300 26" preserveAspectRatio="none"><path d="M0 1h300l-26 24H26z" fill="currentColor" opacity=".85"/></svg><em></em></span><span class="hs hs1"></span><span class="hs hs2"></span></div>`};
const framed=(card,name,st=frameStyle())=>{if(name.startsWith('r-'))return `<div class="framed lfd">${card}${lolRankFrame(name.slice(2))}</div>`;
 const k=name.slice(2),f=FRS[st][1];return `<div class="framed fs-${st}">${card}${f?frame(f,k)+(st==='relief'?fine(k):''):st==='line'?frLine(k):st==='glow'?frGlow(k):st==='hud'?frHud(k):''}</div>`};
/* choosing one: every frame around a small card, in the theme of the moment */
const frBtn=()=>`<button type="button" class="btn hb frb" data-frpick>${ico('frame')}${t('Đổi khung')}</button>`;
function frDialog(){
 const lol=view==='lol'&&LD?.ranks?.length,best=lol&&LD.ranks.filter((r,i)=>i===LD.ranks.findLastIndex(x=>x.q===r.q)).sort((a,b)=>rankNum(b)-rankNum(a))[0],cur=lol&&lolFrame()==='rank'?'rank':frameStyle(),nm=esc((lol?LD.profile?.name:ME?.name)||t('Người chơi')),av=lol&&LD.profile?.icon?limg('profile',LD.profile.icon):ME?.avatar?simg('avatar'):'',
  bk=lol?(document.querySelector('#v-lol .lhero')?.style.backgroundImage||'').replace(/"/g,"'"):ME?.back?`url('${simg('back')}')`:'',card=`<div class="pcard has frc">${bk?`<div class="pback" style="background-image:${bk}"></div>`:''}<span class="pav">${av?`<img src="${av}" alt="">`:`<b>${nm.slice(0,1)}</b>`}</span><b>${nm}</b></div>`,
  one=(id,l,h)=>`<button type="button" class="frp" data-frs="${id}" aria-pressed="${cur===id}"><span class="frv">${h}</span><b>${t(l)}</b></button>`;
 $('#dlgbody').innerHTML=`<div class="row" style="justify-content:space-between"><div><h2 style="font-size:28px">${t('Khung profile')}</h2><p class="muted small" style="margin:2px 0 0">${t('Dùng cho Hồ sơ người chơi, LMHT và Cờ vua. Màu của khung đi theo theme.')}</p></div><button class="btn sm" id="tclose">${t('Đóng')}</button></div><div class="frps">${lol&&best?one('rank','Khung rank của LMHT',framed(card,'r-'+TIERKEY(best))):''}${Object.entries(FRS).map(([k,[l]])=>one(k,l,framed(card,'t-'+frameTheme(),k))).join('')}</div>`;
 const d=$('#dlg');d.classList.add('wide');if(!d.open)d.showModal();$('#tclose').onclick=()=>d.close()}
document.addEventListener('click',e=>{if(e.target.closest?.('[data-frpick]'))return frDialog();const b=e.target.closest?.('[data-frs]');if(!b)return;const s=b.dataset.frs;
 if(s==='rank')LS.set('lolframe','rank');else{LS.set('frstyle',s);if(view==='lol')LS.set('lolframe','theme')}
 for(const x of document.querySelectorAll('.frp'))x.setAttribute('aria-pressed',x===b);render()});
const lolFrame=()=>LS.get('lolframe','rank'); // rank or theme
/* ---------- where to look in a banner: the part with detail, skin and colour, so a narrow cut keeps the hero of the game in it ---------- */
const FOC=(()=>{try{return JSON.parse(LS.get('foc4','{}'))}catch(e){return {}}})(),focBusy={},FOCFIX={'3489700':[.61,.5],'2909400':[.5,.45]}; // FOC: app -> [x, y, grid of salGrid]
function lookAt(im){
 const W=96,H=Math.max(16,Math.round(W*im.naturalHeight/im.naturalWidth)),c=document.createElement('canvas');c.width=W;c.height=H;const x=c.getContext('2d',{willReadFrequently:true});x.drawImage(im,0,0,W,H);
 const d=x.getImageData(0,0,W,H).data,L=new Float32Array(W*H),col=new Float32Array(W),row=new Float32Array(H);for(let i=0;i<W*H;i++)L[i]=(d[i*4]*3+d[i*4+1]*6+d[i*4+2])/2550;
 for(let y=1;y<H-1;y++)for(let q=1;q<W-1;q++){const i=y*W+q,r=d[i*4]/255,g=d[i*4+1]/255,b=d[i*4+2]/255,e=Math.abs(4*L[i]-L[i-1]-L[i+1]-L[i-W]-L[i+W]),mx=Math.max(r,g,b),mn=Math.min(r,g,b),
  skin=r>.35&&r>g&&g>b*.95&&r-b>.08&&r-b<.42&&mx-mn<.45?1:0,s=(e*1.6+skin*.30*(L[i]>.3&&L[i]<.9?1:.3)+(mx-mn)*.10)*(1-.35*Math.abs(q/W-.5)*2);col[q]+=s;row[y]+=s}
 const win=Math.round(W*.2);let best=0,at=W/2,sum=0;for(let q=0;q<win;q++)sum+=col[q];for(let q=win;q<=W;q++){if(sum>best){best=sum;at=q-win/2}sum+=(col[q]||0)-col[q-win]}
 let a=0,b=0;for(let y=0;y<H;y++){a+=row[y]*y;b+=row[y]}return [+(at/W).toFixed(3),+((b?a/b:H/2)/H).toFixed(3)]}
/* how much goes on in each part of a banner, 48 x 16 cells of 0..z: detail, skin, colour and what stands out from the rest. A logo should not lie there */
function salGrid(im){
 const W=96,H=32,c=document.createElement('canvas');c.width=W;c.height=H;const x=c.getContext('2d',{willReadFrequently:true});x.drawImage(im,0,0,W,H);
 const d=x.getImageData(0,0,W,H).data,L=new Float32Array(W*H),m=[0,0,0],g=new Float32Array(48*16);for(let i=0;i<W*H;i++){L[i]=(d[i*4]*3+d[i*4+1]*6+d[i*4+2])/2550;m[0]+=(d[i*4]-d[i*4+1])/255/(W*H);m[1]+=(d[i*4+1]-d[i*4+2])/255/(W*H);m[2]+=L[i]/(W*H)}
 for(let y=0;y<H;y++)for(let q=0;q<W;q++){const i=y*W+q,r=d[i*4]/255,gr=d[i*4+1]/255,b=d[i*4+2]/255,mx=Math.max(r,gr,b),mn=Math.min(r,gr,b),
  e=Math.abs(4*L[i]-L[q?i-1:i]-L[q<W-1?i+1:i]-L[y?i-W:i]-L[y<H-1?i+W:i]),skin=r>.35&&r>gr&&gr>b*.95&&r-b>.08&&r-b<.42&&mx-mn<.45?1:0;
  g[(y>>1)*48+(q>>1)]+=e*1.2+skin*.3+(mx-mn)*.15+(Math.abs(r-gr-m[0])+Math.abs(gr-b-m[1]))*1.8+Math.abs(L[i]-m[2])*.25}
 // spread a little so that the flat inside of a figure counts too, and take away what the whole background has anyway
 const s=Array.from(g,(v,i)=>{let a=0,n=0;for(let y=-1;y<2;y++)for(let q=-1;q<2;q++){const u=g[i+y*48+q];if(u!==undefined&&(i%48)+q>=0&&(i%48)+q<48){a+=u;n++}}return a/n}),o=[...s].sort((a,b)=>a-b),lo=o[s.length*.25|0],top=o[s.length*.95|0]-lo||1;
 return s.map(v=>Math.max(0,Math.min(35,Math.round((v-lo)/top*35))).toString(36)).join('')}
/* the logo of an opened tile: top left as always, unless the picture's hero is there. Then the cut moves a little, or the logo goes to the right or gets smaller.
   W, H: the open tile; w: the banner's width in it; o: the left edge of the cut as a share of the banner */
function placeLogo(e,f,W,H,w,o){
 const box=e.parentElement.querySelector('.plg'),im=box?.querySelector('img');if(!im)return o;
 box.style.cssText='';
 if(matchMedia('(max-width:600px)').matches||!f[2])return o;
 if(!im.complete){im.addEventListener('load',()=>aim1(e),{once:true});return o}
 const lw=im.offsetWidth,lh=im.offsetHeight;if(!lw||!lh)return o;
 const low=H-(box.parentElement.querySelector('.pt3>span').scrollHeight+61)-4,G=f[2],vw=W/w, // low: the top of the hours number
  // how busy the picture is under the logo, by thirds of its length: one end on a face is as bad as all of it
  under=(c,x,bw,bh)=>{const S=[0,0,0],N=[0,0,0],x0=(c+x/w)*48,x1=(c+(x+bw)/w)*48,y0=6/H*16,y1=(6+bh)/H*16;
   for(let r=Math.max(0,y0|0);r<Math.min(16,y1);r++)for(let q=Math.max(0,x0|0);q<Math.min(48,x1);q++){const a=(Math.min(x1,q+1)-Math.max(x0,q))*(Math.min(y1,r+1)-Math.max(y0,r)),k=Math.min(2,Math.max(0,(q+.5-x0)/(x1-x0)*3|0));S[k]+=a*parseInt(G[r*48+q],36)/35;N[k]+=a}
   const v=S.map((s,i)=>s/(N[i]||1));return Math.max(...v)*.7+(v[0]+v[1]+v[2])*.1};
 // a cut has to hold nearly as much of what stands out as the usual one, and the strongest thing in that
 const col=new Float32Array(48);for(let i=0;i<768;i++)col[i%48]+=(parseInt(G[i],36)/35)**2;
 const held=c=>col.reduce((a,v,q)=>a+v*Math.max(0,Math.min(q+1,(c+vw)*48)-Math.max(q,c*48)),0),had=held(o)||1;
 let peak=0,pv=0;for(let q=Math.max(4,Math.ceil(o*48)+2);q<Math.min(44,(o+vw)*48-2);q++){let v=0;for(let i=q-4;i<=q+4;i++)v+=col[i];if(v>pv){pv=v;peak=q}}
 const cuts=[o];for(let i=-4;i<=4;i++){const c=o+i*.025;if(i&&c>=0&&c<=1-vw&&held(c)>=had*.9&&(!pv||c*48<=peak-3&&(c+vw)*48>=peak+3))cuts.push(c)}
 let base,best;
 for(const c of cuts)for(const k of [1,.85,.72])for(const right of [0,1]){
  const bw=lw*k,bh=lh*k,x=right?W-16-bw:16;if(x<8||14+bh>low)continue;
  const raw=under(c,x-8,bw+16,bh+20),cost=raw+right*.1+(1-k)*.35+Math.abs(c-o)*.45+Math.max(0,had-held(c))/had*.5,q={c,k,x,right,raw,cost};
  if(!base)base=q;if(!best||cost<best.cost)best=q}
 if(!best||base.raw<.2||base.cost-best.cost<.05||best.raw>Math.max(.4,base.raw*.55))return o; // nothing much under it now, or no place that is really free
 if(best.right)box.style.left=best.x.toFixed(0)+'px';
 if(best.k<1)box.style.setProperty('--lk',best.k);
 return best.c}
async function aim1(e){
 const app=e.dataset.foc,f=FOC[app];
 if(f?.[2]===undefined){if(!focBusy[app])focBusy[app]=(async()=>{const im=new Image();im.src=art(app,'hero');try{await im.decode();FOC[app]=[...(FOCFIX[app]||lookAt(im)),salGrid(im)]}catch(x){FOC[app]=[.5,.4,'']}LS.set('foc4',JSON.stringify(FOC))})();await focBusy[app];if(!FOC[app])return;return aim1(e)}
 const W=+e.dataset.fw||e.clientWidth,H=e.clientHeight;if(!W||!H)return;const iw=1920,ih=620,s=Math.max(W/iw,H/ih),w=iw*s,h=ih*s,p=(c,full,box)=>full-box<1?50:Math.max(0,Math.min(100,(c*full-box/2)/(full-box)*100));
 let px=p(f[0],w,W);if(e.classList.contains('ph1')&&w-W>=1){const o=px/100*(w-W)/w,c=placeLogo(e,f,W,H,w,o);if(c!==o)px=c*w/(w-W)*100}
 e.style.backgroundPosition=`${px.toFixed(1)}% ${p(Math.min(f[1],.45),h,H).toFixed(1)}%`}
function aimAll(){for(const p of document.querySelectorAll('.ptop')){const n=[...p.children].filter(c=>c.offsetWidth).length,W=p.clientWidth-10*(n-1),grid=getComputedStyle(p).display==='grid'; // narrow windows hide the last tiles, phones lay them in a grid
  for(const e of p.querySelectorAll('[data-foc]'))if(grid)delete e.dataset.fw;else e.dataset.fw=Math.round(W*2.6/(n+1.6))}for(const e of document.querySelectorAll('[data-foc]'))aim1(e)}
addEventListener('resize',()=>{clearTimeout(aimAll.t);aimAll.t=setTimeout(aimAll,150)});
