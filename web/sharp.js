/* ---------- sharper pictures: twice the size with a neural network, worked out by this PC's graphics card (WebGPU) ----------
   Some games only have pictures of 1920 by 1080. Shown over a wide window they look soft, so the page enlarges them once with Real-ESRGAN's small network
   (realesr-general-x4v3 by Xintao Wang and others, see THIRD_PARTY.md) and GameLog keeps the result next to the original. An RTX 5070
   takes ten seconds for a picture, in short steps so that nothing else on the screen has to wait. Not while a game runs or another window is in use, and not on a
   graphics card that would need long for it. */
const SHARP={gpu:null,busy:false,timer:0};
const SHTILE=256,SHPAD=14;                                 // the picture goes through in tiles that overlap by twice the pad
const SHCONV=`struct Z{w:u32,h:u32,ni:u32,no:u32}
@group(0) @binding(0) var<storage,read> a:array<vec4f>;
@group(0) @binding(1) var<storage,read_write> b:array<vec4f>;
@group(0) @binding(2) var<storage,read> k:array<mat4x4f>;
@group(0) @binding(3) var<storage,read> q:array<vec4f>;
@group(0) @binding(4) var<uniform> z:Z;
@compute @workgroup_size(8,8) fn main(@builtin(global_invocation_id) g:vec3u){
 if(g.x>=z.w||g.y>=z.h){return;}
 let o=g.z;var v=q[o];
 for(var p=0u;p<9u;p++){
  let x=i32(g.x+p%3u)-1;let y=i32(g.y+p/3u)-1;
  if(x<0||y<0||x>=i32(z.w)||y>=i32(z.h)){continue;}
  let s=(u32(y)*z.w+u32(x))*z.ni;let t=(o*9u+p)*z.ni;
  for(var i=0u;i<z.ni;i++){v+=k[t+i]*a[s+i];}}
 if(z.no==16u){v=select(v,v*q[z.no+o],v<vec4f(0));} // all but the last layer
 b[(g.y*z.w+g.x)*z.no+o]=v;}`;
const SHPACK=`struct Z{w:u32,h:u32,ni:u32,no:u32}
@group(0) @binding(0) var<storage,read> a:array<vec4f>;
@group(0) @binding(1) var<storage,read_write> b:array<u32>;
@group(0) @binding(2) var<storage,read> s:array<vec4f>;
@group(0) @binding(4) var<uniform> z:Z;
@compute @workgroup_size(8,8) fn main(@builtin(global_invocation_id) g:vec3u){
 if(g.x>=z.w||g.y>=z.h){return;}
 let n=g.y*z.w+g.x;let c=s[n].rgb;
 for(var j=0u;j<2u;j++){for(var i=0u;i<2u;i++){var r=c; // the network makes sixteen points of each one; four of them give one of ours
  for(var h=0u;h<3u;h++){let m=h*4u+j*2u;let u=a[n*12u+m];let l=a[n*12u+m+1u];r[h]+=.25*select(u.x+u.y+l.x+l.y,u.z+u.w+l.z+l.w,i>0u);}
  b[(g.y*2u+j)*z.w*2u+g.x*2u+i]=pack4x8unorm(vec4f(clamp(r,vec3f(0),vec3f(1)),1));}}}`;
const half=h=>{const s=h&0x8000?-1:1,e=h>>10&31,m=h&1023;return s*(e?2**(e-15)*(1+m/1024):2**-14*(m/1024))}; // 16-bit numbers
async function sharpGPU(){
 if(SHARP.gpu)return SHARP.gpu;
 const ad=await navigator.gpu?.requestAdapter({powerPreference:'high-performance'});if(!ad||ad.info?.isFallbackAdapter)return null;
 const d=await ad.requestDevice(),raw=new Uint16Array(await (await fetch('/sharp.bin')).arrayBuffer());let at=0;
 const take=n=>{const f=new Float32Array(n);for(let i=0;i<n;i++)f[i]=half(raw[at++]);return f};
 const buf=(n,usage,f)=>{const x=d.createBuffer({size:n,usage,mappedAtCreation:!!f});if(f){new Float32Array(x.getMappedRange()).set(f);x.unmap()}return x},ST=GPUBufferUsage.STORAGE,CD=GPUBufferUsage.COPY_DST,CS=GPUBufferUsage.COPY_SRC;
 const L=[];for(let l=0;l<34;l++){const ni=l?64:3,no=l===33?48:64,w=take(ni*no*9),bias=take(no),pr=l<33?take(64):[],n4=l?16:1,o4=no/4,k=new Float32Array(o4*9*n4*16);
  for(let o=0;o<no;o++)for(let i=0;i<ni;i++)for(let p=0;p<9;p++)k[(((o>>2)*9+p)*n4+(i>>2))*16+(i&3)*4+(o&3)]=w[(o*ni+i)*9+p];
  L.push({k:buf(k.byteLength,ST,k),q:buf(4*(no+pr.length),ST,[...bias,...pr]),n4,o4})}
 const T=SHTILE,mk=async code=>d.createComputePipelineAsync({layout:'auto',compute:{module:d.createShaderModule({code}),entryPoint:'main'}});
 const G={d,L,src:buf(T*T*16,ST|CD),f:[0,1].map(()=>buf(T*T*256,ST)),out:buf(T*T*16,ST|CS),read:buf(T*T*16,GPUBufferUsage.MAP_READ|CD),conv:await mk(SHCONV),pack:await mk(SHPACK)};
 d.lost.then(()=>{if(SHARP.gpu===G)SHARP.gpu=null});return SHARP.gpu=G}
/* one tile: w by h points in, four numbers each; twice that out */
async function sharpTile(G,px,w,h){
 const {d,L}=G,un=[];let enc=d.createCommandEncoder();d.queue.writeBuffer(G.src,0,px);
 const pass=(p,bufs,z,n)=>{const u=d.createBuffer({size:16,usage:GPUBufferUsage.UNIFORM|GPUBufferUsage.COPY_DST});un.push(u);d.queue.writeBuffer(u,0,new Uint32Array(z));
  const e=enc.beginComputePass();e.setPipeline(p);e.setBindGroup(0,d.createBindGroup({layout:p.getBindGroupLayout(0),entries:[...bufs.map((b,i)=>({binding:i,resource:{buffer:b}})),{binding:4,resource:{buffer:u}}]}));e.dispatchWorkgroups(Math.ceil(w/8),Math.ceil(h/8),n);e.end()};
 for(let i=0;i<L.length;i++){const l=L[i];pass(G.conv,[i?G.f[(i+1)%2]:G.src,G.f[i%2],l.k,l.q],[w,h,l.n4,l.o4],l.o4);
  if(i%4===3){d.queue.submit([enc.finish()]);await d.queue.onSubmittedWorkDone();enc=d.createCommandEncoder()}} // let the others draw
 pass(G.pack,[G.f[1],G.out,G.src],[w,h,0,0],1);
 enc.copyBufferToBuffer(G.out,0,G.read,0,w*h*16);d.queue.submit([enc.finish()]);
 await G.read.mapAsync(GPUMapMode.READ,0,w*h*16);const r=new Uint8ClampedArray(G.read.getMappedRange(0,w*h*16).slice(0));G.read.unmap();un.forEach(u=>u.destroy());return r}
/* the whole picture as a canvas of twice the size, null when go() says stop or there is no fit graphics card, 'slow' when it would take longer than limit seconds */
async function sharpen(im,limit=30,go=()=>true){
 const G=await sharpGPU();if(!G)return null;
 const W=im.naturalWidth,H=im.naturalHeight,c=new OffscreenCanvas(W,H),x=c.getContext('2d',{willReadFrequently:true});x.drawImage(im,0,0);const s=x.getImageData(0,0,W,H).data;
 const o=new OffscreenCanvas(W*2,H*2),ox=o.getContext('2d'),P=SHPAD,I=SHTILE-2*P,cuts=n=>{const m=Math.max(1,Math.ceil((n-2*P)/I));return [...Array(m)].map((_,i)=>[i?P+i*I:0,i<m-1?P+(i+1)*I:n])};
 const xs=cuts(W),ys=cuts(H),n=xs.length*ys.length;let done=0,t0=0;
 for(const [y0,y1] of ys)for(const [x0,x1] of xs){if(!go())return null;
  const a=Math.max(0,x0-P),b=Math.max(0,y0-P),w=Math.min(W,x1+P)-a,h=Math.min(H,y1+P)-b,px=new Float32Array(w*h*4);
  for(let r=0,i=0;r<h;r++)for(let j=((b+r)*W+a)*4,e=j+w*4;j<e;j++,i++)px[i]=(i&3)===3?0:s[j]/255;
  const q=await sharpTile(G,px,w,h);ox.putImageData(new ImageData(q,w*2,h*2),a*2,b*2,(x0-a)*2,(y0-b)*2,(x1-x0)*2,(y1-y0)*2);
  if(++done===2)t0=performance.now();else if(done===5&&(performance.now()-t0)/3*n/1000>limit)return 'slow'}
 return o}
/* the picture you see, the one that comes next, then those that wait for it (wallSet) */
const sharpCan=()=>!REMOTE&&!demo&&!!navigator.gpu&&!SHARP.none&&Date.now()-LS.get('sharpslow',0)>2592e6;
const sharpSmall=(w,h)=>w<3000&&Math.max(innerWidth/w,innerHeight/h)*(devicePixelRatio||1)>1.15;
const sharpWait=w=>{if(!w.n||w.s||w.no||!sharpCan())return false;const d=sharpDim()[w.v];return !d||sharpSmall(...d)};
const sharpDone=()=>{wallSet(W0.all,true);wallBtn()};
function sharpNo(){SHARP.none=true;sharpDone()} // no fit graphics card: they join as they are
const sharpDim=()=>{try{return JSON.parse(LS.get('walldim','{}'))}catch(e){return {}}};              // how large each picture is, once it was loaded
function sharpSoon(ms=1800){clearTimeout(SHARP.timer);if(!W0.key||!sharpCan())return;SHARP.timer=setTimeout(sharpNext,ms)}
async function sharpNext(){
 const key=W0.key,go=()=>W0.key===key&&!document.hidden&&document.hasFocus()&&!(S?.live||[]).length;if(SHARP.busy||!go())return;
 const app=W0.app,dim=sharpDim(),L=W0.list,w=[L[W0.i],L[(W0.i+1)%L.length],...W0.all.filter(w=>w.n&&!wOut(w))].find(w=>w?.v&&!w.m&&!w.s&&!w.no&&!/webp$/i.test(w.c||'')&&(!dim[w.v]||sharpSmall(...dim[w.v]))&&w.u.startsWith('/api/art'));if(!w){SHARP.gpu?.d.destroy();SHARP.gpu=null;return}
 SHARP.busy=true;
 try{
  const f=await fetch(w.u);if(f.headers.get('X-Wall')==='0')throw 0; // it could not be fetched, this is the game's banner in its place
  const im=new Image();im.src=URL.createObjectURL(await f.blob());await im.decode();URL.revokeObjectURL(im.src);const iw=im.naturalWidth,ih=im.naturalHeight;
  if(!dim[w.v]){dim[w.v]=[iw,ih];LS.set('walldim',JSON.stringify(dim))}
  if(!sharpSmall(iw,ih)){if(w.n)sharpDone()}
  else{const c=await sharpen(im,30,go);
   if(c==='slow'){LS.set('sharpslow',Date.now());sharpNo();return}
   if(!c&&go()&&!SHARP.gpu){sharpNo();return}
   if(!c)w.no=go();
   else{let o=c;const k=Math.min(3840/c.width,3840/c.height);if(k<1){o=new OffscreenCanvas(Math.round(c.width*k),Math.round(c.height*k));const x=o.getContext('2d');x.imageSmoothingQuality='high';x.drawImage(c,0,0,o.width,o.height)}
    const r=await (await fetch(`/api/walls/sharp?app=${app}&v=${w.v}`,{method:'POST',headers:{'Content-Type':'application/octet-stream'},body:await o.convertToBlob({type:'image/jpeg',quality:.93})})).json();
    if(r.ok){w.s=true;w.u+='&s=1';if(W0.key===key)sharpDone();const n=new Image();n.src=w.u;await n.decode();const e=W0.on;if(e?._v===w.v&&e._im){e._im=n;e.lastChild.style.backgroundImage=`url("${w.u}")`}}else w.no=true}}
 }catch(e){w.no=true}finally{SHARP.busy=false}
 if(w.no&&w.n&&W0.key===key)sharpDone();
 if(W0.key===key)sharpSoon(2500)}
