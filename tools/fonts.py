"""Fonts for the game themes: subsets of free fonts, with Vietnamese letters composed where the original has none.
A changed font gets a new name (SIL OFL, reserved names)."""
import sys, os, math, random, unicodedata
from fontTools.ttLib import TTFont
from fontTools.merge import Merger
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.pens.recordingPen import DecomposingRecordingPen
from fontTools.pens.transformPen import TransformPen
from fontTools.pens.boundsPen import BoundsPen
from fontTools.pens.cu2quPen import Cu2QuPen
from fontTools import subset
F=os.environ.get('FONTSOURCE','node_modules/@fontsource/')  # npm i @fontsource/<name> for each font below
OUT=os.path.join(os.path.dirname(os.path.abspath(__file__)),'..','web','fonts','')
def load(pkg,w,parts=('latin','latin-ext','vietnamese')):
    fs=[]
    for k in parts:
        p=f'{F}{pkg}/files/{pkg}-{k}-{w}-normal.woff2'
        if os.path.exists(p):
            f=TTFont(p); f.flavor=None; q=f'/tmp/_{pkg}_{k}_{w}.ttf'
            for t in ('GSUB','GPOS','GDEF','STAT','fvar','gvar','HVAR','MVAR','avar'):
                if t in f and k!='latin': del f[t]
            f.save(q); fs.append(q)
    return TTFont(fs[0]) if len(fs)==1 else fs
VN=[c for c in map(chr,range(0xc0,0x1f00)) if c in 'ÀÁÂÃÈÉÊÌÍÒÓÔÕÙÚÝàáâãèéêìíòóôõùúýĂăĐđĨĩŨũƠơƯư' or 0x1ea0<=ord(c)<=0x1ef9]
def glyphs(font): return font.getGlyphSet(), font.getBestCmap()
def bounds(gs,n): b=BoundsPen(gs); gs[n].draw(b); return b.bounds
def draw(gs,n,pen,t=(1,0,0,1,0,0)):
    r=DecomposingRecordingPen(gs); gs[n].draw(r); r.replay(TransformPen(pen,t))
KEEP=set(range(0x20,0x7f))|{ord(c) for c in 'ÄÖÜäöüß·–—‘’“”„…×°%•€²½→←✓'}|{ord(c) for c in VN}|{0xa0,0xc7,0xe7,0xd1,0xf1,0xc5,0xe5,0xd8,0xf8,0xc6,0xe6,0xce,0xee,0xcf,0xef,0xcb,0xeb,0xdb,0xfb}
def merged(pkg,w):
    x=load(pkg,w)
    return x if isinstance(x,TTFont) else Merger().merge(x)
def rename(f,name):
    for r in list(f['name'].names):
        if r.nameID in (1,3,4,6,16,17,21,22): f['name'].removeNames(nameID=r.nameID)
    for i,v in ((1,name),(2,'Regular'),(3,name+' 1'),(4,name),(6,name.replace(' ',''))): f['name'].setName(v,i,3,1,0x409)
def save(f,file,name=None,chars=KEEP):
    o=subset.Options(); o.layout_features=['kern','liga','lnum','tnum']; o.notdef_outline=True; o.hinting=False; o.name_IDs=['*'] if name else [0,1,2,3,4,5,6,13,14]; o.flavor='woff2'; o.drop_tables+=['DSIG','STAT','HVAR','MVAR']
    if name: rename(f,name)
    s=subset.Subsetter(o); s.populate(unicodes=chars); s.subset(f); f.flavor='woff2'; f.save(OUT+file); g=f.getBestCmap(); print(file,os.path.getsize(OUT+file)//1024,'KB',len(g),'missing',''.join(c for c in VN if ord(c) not in g)[:40])
class Marks:
    """diacritics from a donor font of similar colour"""
    def __init__(s,donor,scale,weight=0):
        s.gs,s.cm=glyphs(donor); s.k=scale; s.up=donor['head'].unitsPerEm
        s.src={'\u0300':0x300,'\u0301':0x301,'\u0303':0x303,'\u0309':0x309,'\u0302':0x2c6,'\u0306':0x2d8,'\u0323':0x323}
    def put(s,pen,m,cx,y,kx=1,ky=1,bottom=True):
        n=s.cm.get(s.src[m])
        if not n and m=='\u0306': # a plain bowl
            u=s.up*.001; w,h=290*u*kx*s.k,98*u*ky*s.k; x,z=cx-w/2,(y if bottom else y-h); e=w*.085
            pen.moveTo((x,z+h)); pen.lineTo((x+e,z+h)); pen.qCurveTo((x+w*.2,z+h*.42),(cx,z+h*.42)); pen.qCurveTo((x+w*.8,z+h*.42),(x+w-e,z+h)); pen.lineTo((x+w,z+h)); pen.qCurveTo((x+w*.93,z),(cx,z)); pen.qCurveTo((x+w*.07,z),(x,z+h)); pen.closePath(); return w,h
        b=bounds(s.gs,n); kx*=s.k; ky*=s.k; w=(b[2]-b[0])*kx; h=(b[3]-b[1])*ky
        draw(s.gs,n,pen,(kx,0,0,ky,cx-w/2-b[0]*kx,(y if bottom else y-h)-b[1]*ky)); return w,h
def compose(f,mk,gap,small=1.0,horn=1.0,only=None):
    gs,cm=glyphs(f); glyf=f['glyf']; hm=f['hmtx']; add={}; upm=f['head'].unitsPerEm; capH=bounds(gs,cm[ord('H')])[3]
    for ch in VN:
        if ord(ch) in cm and not only: continue
        d=unicodedata.normalize('NFD',ch); base,ms=d[0],list(d[1:])
        pen=TTGlyphPen(None); p=Cu2QuPen(pen,1.0) if False else pen
        if ch in 'Đđ': base={'Đ':'D','đ':'d'}[ch]; ms=['bar']
        bn=cm[ord(base)]
        if base=='i' and any(m!='\u0323' for m in ms) and 0x131 in cm: bn=cm[0x131]
        b=bounds(gs,bn); adv=hm[bn][0]; draw(gs,bn,p); H=b[3]; cx=(b[0]+b[2])/2; sc=1.0 if base.isupper() else small
        g=gap*sc; y=H+g; top=[m for m in ms if m in '\u0300\u0301\u0302\u0303\u0306\u0309']
        for m in ms:
            if m=='bar':
                st=upm*.055*sc; yy=H*.5 if base=='D' else H*.80; x0=b[0]-upm*.02 if base=='D' else cx; x1=x0+upm*(.30 if base=='D' else .33)*sc
                p.moveTo((x0,yy-st/2));p.lineTo((x0,yy+st/2));p.lineTo((x1,yy+st/2));p.lineTo((x1,yy-st/2));p.closePath()
            if m=='\u0323': mk.put(p,m,cx,-gap*1.1*sc,sc,sc,False)
            if m=='\u031b':
                u=upm*.001*horn*sc; x=b[2]-(95*u if base in 'Oo' else 40*u); t=H-(H*.10 if base in 'Oo' else 0)
                p.moveTo((x,t-25*u)); p.lineTo((x+20*u,t+22*u)); p.qCurveTo((x+98*u,t+30*u),(x+100*u,t+88*u)); p.qCurveTo((x+100*u,t+112*u),(x+78*u,t+122*u)); p.qCurveTo((x+96*u,t+146*u),(x+128*u,t+140*u)); p.qCurveTo((x+168*u,t+128*u),(x+162*u,t+72*u)); p.qCurveTo((x+152*u,t-14*u),(x+40*u,t-30*u)); p.closePath(); adv=max(adv,int(x+175*u))
        if len(top)==1: mk.put(p,top[0],cx,y,sc,sc)
        elif len(top)==2:
            w,h=mk.put(p,top[0],cx,y,sc,sc*.86); m=top[1]
            if m=='\u0303': mk.put(p,m,cx,y+h*1.08+g*.25,sc*.92,sc*.85)
            else:
                dx={'\u0301':.62,'\u0300':-.62,'\u0309':.66}[m]
                if top[0]=='\u0306': dx*=.0 
                mk.put(p,m,cx+w*dx,y+h*(.52 if dx else .72),sc*.86,sc*.86)
        name='vn%04X'%ord(ch); glyf[name]=pen.glyph(); hm[name]=(int(adv),0); add[ord(ch)]=name
    f.setGlyphOrder(f.getGlyphOrder() if all(n in f.getGlyphOrder() for n in add.values()) else f.getGlyphOrder()+[n for n in add.values() if n not in f.getGlyphOrder()])
    for t in f['cmap'].tables:
        if t.isUnicode(): t.cmap.update(add)
    for n in add.values():
        glyf[n].recalcBounds(glyf); hm[n]=(hm[n][0],glyf[n].xMin)
    f['maxp'].numGlyphs=len(f.getGlyphOrder()); 
    f['hhea'].ascent=max(f['hhea'].ascent,int(capH*1.35))
def rough(f,seg,amp,nick=.05,seed=5,chars=KEEP):
    """edges as if cut by hand: every outline becomes short facets, a little out of true"""
    from fontTools.pens.basePen import BasePen
    q=random.Random(seed); gs,cm=glyphs(f); glyf=f['glyf']; done=set()
    class Flat(BasePen):
        def __init__(s,gs): super().__init__(gs); s.c=[]
        def _moveTo(s,p): s.c.append([p])
        def _lineTo(s,p): s.c[-1].append(p)
        def _curveToOne(s,a,b,c): pass
        def _qCurveToOne(s,a,b):
            p0=s.c[-1][-1]
            for i in range(1,5): t=i/4; s.c[-1].append(tuple((1-t)**2*p0[k]+2*t*(1-t)*a[k]+t*t*b[k] for k in (0,1)))
    todo={}
    for c in chars:
        n=cm.get(c)
        if n and n not in todo: r=Flat(gs); gs[n].draw(r); todo[n]=r.c
    for n,cs in todo.items():
        pen=TTGlyphPen(None)
        for P in cs:
            if len(P)<3: continue
            if math.dist(P[0],P[-1])>1: P=P+[P[0]]
            L=sum(math.dist(a,b) for a,b in zip(P,P[1:])); out=[]; 
            for a,b in zip(P,P[1:]):
                l=math.dist(a,b)
                if l<1: continue
                k=max(1,round(l/seg)); nx,ny=(b[1]-a[1])/l,-(b[0]-a[0])/l
                for i in range(k):
                    t=(i+(q.uniform(-.25,.25) if i else 0))/k; j=q.gauss(0,amp)*(1 if i else .7)
                    if i and q.random()<nick: j-=amp*q.uniform(1.5,3.2)*(1 if q.random()<.5 else -1)
                    out.append((round(a[0]+(b[0]-a[0])*t+nx*j),round(a[1]+(b[1]-a[1])*t+ny*j)))
            # short curve steps thinned to the same facet length
            thin=[out[0]]
            for p in out[1:]:
                if math.dist(p,thin[-1])>=seg*.45: thin.append(p)
            if len(thin)<3: thin=out
            pen.moveTo(thin[0]); [pen.lineTo(p) for p in thin[1:]]; pen.closePath()
        g=pen.glyph(); adv=f['hmtx'][n][0]; glyf[n]=g; g.recalcBounds(glyf); f['hmtx'][n]=(adv,getattr(g,'xMin',0))
if __name__=='__main__':
    don=merged('eb-garamond',600); k=don['head'].unitsPerEm
    f=merged('cinzel',600)
    for t in f['cmap'].tables:
        for c in (0x110,0x111): t.cmap.pop(c,None)
    compose(f,Marks(don,1000/k*1.02),62,small=.82); save(f,'exp-600.woff2','GL Lumiere')
    f=load('gupter',700,('latin',)); f=f if isinstance(f,TTFont) else f; compose(f,Marks(don,f['head'].unitsPerEm/k*.95),45,small=1); save(f,'run-700.woff2','GL Mako')
    f=merged('league-gothic',400); rough(f,95,4.6,.07); save(f,'out-400.woff2','GL Outlaw')
    for w in (500,700): # figures of equal height by default
        f=merged('alegreya-sans',w)
        for t in f['cmap'].tables:
            for i,n in enumerate('zero one two three four five six seven eight nine'.split()): t.cmap[48+i]=n+'.lf'
        save(f,f'als-{w}.woff2')
    for pkg,w,file in (('rokkitt',400,'rok-400'),('rokkitt',600,'rok-600'),('josefin-sans',400,'jos-400'),('josefin-sans',600,'jos-600'),('philosopher',700,'phi-700'),('fira-sans-condensed',400,'fir-400'),('fira-sans-condensed',600,'fir-600'),('saira-semi-condensed',400,'ssc-400'),('saira-semi-condensed',600,'ssc-600')): save(merged(pkg,w),file+'.woff2',{'jos':'GL Lumiere Text','ssc':'GL Naytiba'}.get(file[:3]))  # those two keep their first name reserved
