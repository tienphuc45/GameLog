/* ---------- icons: a plain set, and one drawn for each theme ---------- */
const L_=(d,x='')=>`<path d="${d}" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" ${x}/>`;
const F_=(d,c,x='')=>`<path d="${d}" fill="${c||'currentColor'}" ${x}/>`;
const C_=(x,y,r,c,a='')=>`<circle cx="${x}" cy="${y}" r="${r}" fill="${c||'currentColor'}" ${a}/>`;
const T_=(d,c,w=1.6)=>`<path d="${d}" fill="none" stroke="${c}" stroke-width="${w}" stroke-linecap="round" stroke-linejoin="round"/>`;
const star=(cx,cy,R,r,n=5,a0=-90)=>{let d='';for(let i=0;i<n*2;i++){const a=(a0+i*180/n)*Math.PI/180,q=i%2?r:R;d+=(i?'L':'M')+(cx+q*Math.cos(a)).toFixed(2)+' '+(cy+q*Math.sin(a)).toFixed(2)}return d+'z'};
const petals=(cx,cy,R,r,n,c,a0=-90)=>[...Array(n)].map((_,i)=>{const a=(a0+i*360/n)*Math.PI/180;return C_((cx+R*Math.cos(a)).toFixed(2),(cy+R*Math.sin(a)).toFixed(2),r,c)}).join('');
const BASEICONS={
 year:L_('M4 20h16M6 20V11h3v9M11 20V5h3v15M16 20v-6h3v6'),
 lol:F_('M5.500 3h8.600l-2.300 2.300v11.400h4.600l3.100-3.400V21H5.500l2.300-2.300V5.300z','none','stroke="currentColor" stroke-width="1.700" stroke-linejoin="round"'),
 frame:L_('M4 4h16v16H4zM8 8h8v8H8zM4 4l4 4M20 4l-4 4M4 20l4-4M20 20l-4-4'),
 chess:L_('M8 20h9M9 17h7M9.5 17c0-3 1.5-4.5 1.5-6.5l-3 1.5-1.5-1.8L9.5 6V4.5L12 5.5c3 .5 5 3 5 6 0 2.5-1 3.5-1 5.5')+C_(11.3,8,.8),
 flag:L_('M5 21V4M5 4.5h12l-2.5 4 2.5 4H5'),pin:L_('M9 4h6l-1 6 3 3H7l3-3zM12 13v7'),copy:L_('M8 8h11v12H8zM5 16V4h11'),x:L_('M6 6l12 12M18 6L6 18'),chev:L_('M5.500 9L12 15.500 18.500 9'),check:L_('M5 12.5l4.5 4.5L19 7'),lock:L_('M6 11h12v9H6zM8.5 11V8a3.5 3.5 0 0 1 7 0v3'),
 brush:L_('M14 4.5l5.5 5.5-7 7a3 3 0 0 1-4 0l-1.5-1.5a3 3 0 0 1 0-4zM8 16.5L4 21'),
 wall:L_('M3 5.500h18v13H3zM3 15.500l5-5 4.500 4.500 3-3 5.500 5')+C_(16,9.200,1.300),
 aim:C_(12,12,6.500,'none','stroke="currentColor" stroke-width="1.800"')+C_(12,12,1.500)+L_('M12 2.500v4M12 17.500v4M2.500 12h4M17.500 12h4'),
 play:F_('M7 4.5v15l12-7.5z'),swap:L_('M4 8h13l-3-3M20 16H7l3 3'),eye:L_('M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z')+C_(12,12,2.6),
 first:L_('M18 6l-7 6 7 6M7 5.500v13'),last:L_('M6 6l7 6-7 6M17 5.500v13'),left:L_('M14.500 5.500L8 12l6.500 6.500'),right:L_('M9.500 5.500L16 12l-6.500 6.500'),pause:F_('M7 5h3.600v14H7zM13.400 5H17v14h-3.600z'),
 star:F_(star(12,12.500,9.500,4.200)),ok:L_('M5 12.500l4.500 4.500L19 7.500'),up:L_('M12 19V5M6 11l6-6 6 6'),down:L_('M12 5v14M6 13l6 6 6-6'),fire:L_('M12 3c1 4 5 5.5 5 10a5 5 0 0 1-10 0c0-2 1-3 2-4 .3 1.5 1 2 2 2.5C11.5 9 11 6 12 3z'),
 's-cut':F_('M3 4h18v5.5L3 6.5z','currentColor','opacity=".95"')+F_('M3 8.7l18 3v4L3 12.7z','currentColor','opacity=".6"')+F_('M3 14.9l18 3V20H3z','currentColor','opacity=".85"'),
 's-card':F_('M3 4h18v4.6H3zM3 9.9h18v4.6H3zM3 15.8h18v4.6H3z','currentColor','opacity=".85"'),
 'g-action':L_('M13.200 2.500L5 13.600h6.200l-.9 7.900L19 10.200h-6.400z'),
 'g-hack':L_('M20 3.500C16 5 9.500 10.500 6.500 15.500M4 13.500l6 5M6.800 16.200L3.500 20.500M4 3.500c2.500 1 5.500 3.400 8 6M20 13.500l-6 5M17.200 16.200l3.300 4.300M14.500 12.500c1.200 1.300 2.200 2.500 3 3.500'),
 'g-souls':L_('M12 2.500c.6 4 5.600 6 5.600 11.300a5.600 5.600 0 0 1-11.200 0c0-2.600 1.300-4.100 2.500-5.400.3 1.700 1 2.600 2 3.100C10.600 8.300 10.900 5.200 12 2.500zM12 13c.4 1.500 1.900 2 1.900 3.700a1.900 1.900 0 0 1-3.800 0C10.100 15 11.600 14.500 12 13zM4 21.500h16'),
 'g-rogue':L_('M6.500 3.500h11a3 3 0 0 1 3 3v11a3 3 0 0 1-3 3h-11a3 3 0 0 1-3-3v-11a3 3 0 0 1 3-3z')+C_(8,8,1.350)+C_(16,8,1.350)+C_(12,12,1.350)+C_(8,16,1.350)+C_(16,16,1.350),
 'g-rpg':L_('M12 2.500l8 2.800v6c0 5-3.200 8.300-8 10.200-4.800-1.900-8-5.200-8-10.200v-6z')+L_('M12 7v9.500M8.600 10.200h6.800'),
 'g-open':L_('M2.500 19.500L9 8l4 6.500 2.200-3.500 6.300 8.500zM7.200 11.200l1.800 1.600 1.700-1.800')+C_(17.5,6,1.900,'none','stroke="currentColor" stroke-width="1.8"'),
 'g-story':L_('M12 6.500C9.500 4.700 6.500 4.300 3 4.500v13.700c3.500-.2 6.500.3 9 2.300 2.500-2 5.500-2.500 9-2.300V4.500c-3.500-.2-6.500.2-9 2zM12 6.500v14'),
 'g-race':L_('M12 2.800a9.200 9.200 0 1 0 0 18.400 9.200 9.200 0 0 0 0-18.400z')+L_('M12 9.700a2.300 2.300 0 1 0 0 4.600 2.300 2.300 0 0 0 0-4.600zM3.200 10.800c3-.9 5-1.300 6.700-.8M20.800 10.800c-3-.9-5-1.300-6.700-.8M12 14.300v6.700'),
 'g-party':L_('M3.500 20.500l4.200-11 6.800 6.800zM13 8.500c0-2.500 1.500-3.500 3-3M15.500 11c2-1.500 4-1 5 .3M17.500 15.500l2.500.5')+C_(10,4.500,1)+C_(20,7,1)+C_(14,3,.8),
 'g-other':L_('M7 7.500h10a4.500 4.500 0 0 1 4.400 3.600l.9 4.600a2.600 2.600 0 0 1-4.600 2.100L16 15.500H8l-1.700 2.300a2.600 2.600 0 0 1-4.600-2.100l.9-4.600A4.500 4.500 0 0 1 7 7.500zM8 10v3.200M6.400 11.600h3.200'),
 's-line':T_('M7 3.5v17','currentColor')+C_(7,6.5,2.2)+C_(7,12.5,2.2)+C_(7,18.5,2.2)+T_('M12 6.5h9M12 12.5h7M12 18.5h9','currentColor',2)};
const snow='#fbf7f0',xr='#e0364a',xg='#2f9e62',xo='#f4c04e';
const tr='#d3202f',to='#f7b72c',tp='#f58db3',tg='#3f8f4b';
const rr='#c8202b',rp='#ead7ab',ro='#d99c34',rb='#6b4526';
const fm='#46dcbc',fb='#7fb0ff',fs_='#cfd9ea',fe='#ff8f4f';
const ab='#b8752b',ag='#dca63a',aa='#1f77ad',am='#f3ead6',ak='#4a3420';
const THEMEICONS={
xmas:{
 cal:F_('M3 9.5L12 3l9 6.5V21H3z',xr)+F_('M2 10L12 2.6 22 10l-1.3 1.7L12 5.4 3.3 11.7z',snow)+F_('M6 12h3.6v3.6H6zM14.4 12H18v3.6h-3.6zM10.2 16.6h3.6V21h-3.6z',xo)+F_(star(12,9.3,2.3,1),snow),
 pad:F_('M4 10h16v11H4z',xg)+F_('M3 7.5h18v3.6H3z',xr)+F_('M10.7 7.5h2.6V21h-2.6z',xo)+T_('M12 7.2C9 7.4 6.5 6.4 7 4.2 7.5 2.2 11 3 12 7.2c1-4.2 4.5-5 5-3 .5 2.2-2 3.2-5 3z',xo,1.7),
 year:C_(12,14,7.5,xr)+T_('M5 12.6c2.4 2 4.7 2 7 0s4.6-2 7 0','#fff',1.7)+T_('M5.6 16.8c2.2 1.8 4.3 1.8 6.4 0s4.2-1.8 6.4 0',xo,1.5)+F_('M10 4.6h4v2.6h-4z',xo)+T_('M12 4.6V3a1.3 1.3 0 0 1 2.3-.8',xo,1.2),
 user:F_('M5 16.5C5 9 9 4 15.5 4c2 0 3.5 1.2 4 3.2l-2.300.6C18.5 10 19 13 19 16.5z',xr)+F_('M3.5 15.5h17a2.3 2.3 0 0 1 0 4.6h-17a2.3 2.3 0 0 1 0-4.6z',snow)+C_(19.3,8.6,2.3,snow),
 lol:F_('M5.500 3h8.600l-2.300 2.300v11.400h4.600l3.100-3.400V21H5.500l2.300-2.300V5.300z',xr)+F_('M5 3.200c1.500-1.600 3-.4 4.300-1.100 1.500-.8 3.500-.6 5.200.7l-1.800 2c-1.200-.8-2-.2-3.100.3-1.400.6-2.800.3-4.600-1.900z',snow)+F_(star(17.500,9,3,1.300),xo),
 chess:F_('M10.6 19h2.8v3h-2.8z','#8a5a33')+F_('M12 4l4.3 5.4h-2.2L18 14h-2.5l4 5.3h-15L8.5 14H6l3.9-4.6H7.7z',xg)+F_(star(12,3.6,2.6,1.1),xo)+C_(10,12.5,.9,xr)+C_(13.8,15.6,.9,xo)+C_(9.3,17.3,.9,snow),
 restore:F_('M8 7h8v7.2l3.6 2.3c1.9 1.2 1.4 4.5-1.4 4.5H14c-3.6 0-6-1.7-6-5.2z',xr)+F_('M6.8 3h10.4v4.6H6.8z',snow)+F_('M15.5 21h2.7c2.4 0 3.1-2.4 1.9-3.9a4 4 0 0 0-4.6 3.9z',snow)+F_(star(11.8,12,2,.9),xo),
 gear:[0,60,120].map(a=>`<g transform="rotate(${a} 12 12)">${T_('M12 2.5v19M9.5 4.7L12 7l2.5-2.3M9.5 19.3L12 17l2.5 2.3','currentColor',1.7)}</g>`).join(''),
 boss:F_('M12 3c3.5 0 5 2.7 5 6 0 4 1.5 5 2 6.5H5c.5-1.5 2-2.5 2-6.5 0-3.3 1.5-6 5-6z',xo)+C_(12,18,2,xr),ach:F_(star(12,12.5,9.5,4),xo)},
tet:{
 cal:F_('M4 5h16v16H4z',snow)+F_('M4 4h16v5H4z',tr)+T_('M8 2.5v3M16 2.5v3',to,1.8)+petals(12,14.8,2.5,1.7,5,to)+C_(12,14.8,1.3,tr),
 pad:F_('M5.5 2.5h13v19h-13z',tr)+F_('M5.5 2.5h13L12 9z','#a5101f')+C_(12,13.2,3.9,to)+F_('M10.7 11.9h2.6v2.6h-2.6z',tr)+T_('M8 19h8',to,1.2),
 year:T_('M12 1.5V4M12 18.5v1.5',to,1.4)+F_('M12 4.5c6 0 8.5 3 8.5 6.8s-2.5 6.7-8.5 6.7-8.5-3-8.5-6.7S6 4.5 12 4.5z',tr)+T_('M12 5c-2.7 2-3.5 4-3.5 6.3S9.3 16 12 17.7M12 5c2.7 2 3.5 4 3.5 6.3S14.7 16 12 17.7',to,1.1)+F_('M8.5 3.7h7v1.8h-7zM8.5 17.3h7v1.8h-7z',to)+T_('M10.3 20v2.7M12 20v3M13.7 20v2.7',to,1),
 user:F_('M12 4l10.5 11.5c-3 1.7-6.5 2.4-10.5 2.4S4.5 17.2 1.5 15.5z','#eccb86')+T_('M12 4.5L6.5 16.8M12 4.5v13M12 4.5l5.5 12.3','#b98a3b',.9)+T_('M2.5 15.7c5.7 2.6 13.3 2.6 19 0','#b98a3b',1.2)+T_('M5 17c1.5 4 12.5 4 14 0',tr,1.3),
 lol:F_('M5.500 3h8.600l-2.300 2.300v11.400h4.600l3.100-3.400V21H5.500l2.300-2.300V5.300z',tr)+T_('M9 5.800v11.800h8',to,1)+petals(16.500,8,2.500,1.800,5,tp)+C_(16.500,8,1.300,to),
 chess:F_('M3.5 3.5h17v17h-17z',tg)+T_('M3.5 9.2h17M3.5 14.8h17M9.2 3.5v17M14.8 3.5v17','#f3e6b0',1.3)+F_('M3.5 3.5h17v17h-17z','none','stroke="#2b6a37" stroke-width="1.4"')+petals(12,12,1.7,1.2,5,tr)+C_(12,12,1,to),
 restore:T_('M3 21C8 19 10 15 11 11S15 4 21 3','#7a4a2b',2)+T_('M10.5 13c3 .5 5-.5 7-2.5M8 17c-2-1-3-3-3-5','#7a4a2b',1.5)+[[17.5,9.5],[5,10.5],[14,5.5]].map(([x,y])=>petals(x,y,1.9,1.45,5,tp)+C_(x,y,.95,tr)).join(''),
 gear:petals(12,12,5.3,4.1,5,to)+C_(12,12,2.7,tr)+petals(12,12,3.9,.55,5,'#fff3c9',-54),
 boss:F_('M4 9h16l-2 10H6z',tr)+`<ellipse cx="12" cy="9" rx="8" ry="3" fill="${snow}"/>`+T_('M6 13l3 5M12 12.5V19M18 13l-3 5',to,1.2)+T_('M3 3l7 5M21 3l-7 5','#8a5a33',1.7),ach:C_(12,12,9,to)+C_(12,12,6.9,'none',`stroke="${tr}" stroke-width="1.1"`)+F_('M9.5 9.5h5v5h-5z',tr)},
rdr2:{
 cal:F_('M4 3.5l4-.8 4 .8 4-.8 4 .8v17l-4 .8-4-.8-4 .8-4-.8z',rp)+T_('M7 6.8h10M8 18.3h8',rb,1.6)+F_('M8 9h8v7H8z',rb)+C_(12,11.6,1.5,rp)+F_('M9.3 16c.3-2 1.3-2.7 2.7-2.7s2.400.7 2.7 2.7z',rp)+C_(12,3.8,1,rr),
 pad:C_(12,12,9.5,'#8d8478')+C_(12,12,7.9,'#5d554b')+[0,60,120,180,240,300].map(a=>{const q=a*Math.PI/180;return C_((12+5*Math.cos(q)).toFixed(2),(12+5*Math.sin(q)).toFixed(2),1.85,a===60?rr:ro)+C_((12+5*Math.cos(q)).toFixed(2),(12+5*Math.sin(q)).toFixed(2),.7,'#7a4d12')}).join('')+C_(12,12,1.5,rp),
 year:T_('M4 20.5l16-3M4 17.5l16 3',rb,2.8)+F_('M12 2c.8 3.3 5.5 5.3 5.5 9.8 0 3.2-2.4 5.2-5.5 5.2s-5.5-2-5.5-5.2c0-2 1-3.3 2.2-4.300.2 1.500.8 2.2 1.7 2.5C10.2 7.3 10.7 4.5 12 2z',rr)+F_('M12 9c.4 1.7 2.6 2.3 2.6 4.5 0 1.7-1.2 2.7-2.6 2.7s-2.6-1-2.6-2.7C9.4 11.7 11.4 11 12 9z',ro),
 user:F_('M1.5 15c1.5-.8 3-.3 4.800.4C6.5 9 7.5 5 9.5 5c1.2 0 1.500.8 2.500.8S13.3 5 14.5 5c2 0 3 4 3.2 10.4 1.8-.7 3.3-1.2 4.8-.4-1.5 3.2-6 4.5-10.5 4.5S3 18.2 1.5 15z',rb)+F_('M6.4 13.2c3.7 1.3 7.5 1.3 11.2 0l.1 2.4c-3.8 1.2-7.6 1.2-11.4 0z',rr),
 lol:F_('M4.800 3.300l9.600-.6-.4 2.700-1.900.4-.2 10.700 4.300.2 1.200-3.300 2.300.1-.7 7.600-14 .2-.3-2.500 2.300-.4.200-12.300-2.500-.2z',rr)+F_(star(17.200,7,2.900,1.250),ro),
 chess:F_('M7 21h11l-1-3.5c1.5-2 2-4 2-6.5C19 6.5 15.5 3.5 11 3l-.5 2.2L4 10l1.5 3.2 4-1.2c-.3 2.5-2.8 4-2.5 9z',rb)+T_('M13 4.5c3.5 1.5 4 5 3.5 9',ro,1.7)+C_(10.6,8,.9,rp),
 restore:F_('M4 9h16v9.5a2.5 2.5 0 0 1-2.5 2.5h-11A2.5 2.5 0 0 1 4 18.5z','#8a5a33')+F_('M3.5 7.5h17V12c0 2-3.8 3.5-8.5 3.5S3.5 14 3.5 12z',rb)+T_('M8 7.5V5.5A2.5 2.5 0 0 1 10.5 3h3A2.5 2.5 0 0 1 16 5.5v2',ro,1.7)+F_('M10.5 13h3v4.5h-3z',ro),
 gear:F_(star(12,12.3,9.3,4.2),ro)+[...Array(5)].map((_,i)=>{const a=(-90+i*72)*Math.PI/180;return C_((12+9.3*Math.cos(a)).toFixed(2),(12.3+9.3*Math.sin(a)).toFixed(2),1.5,ro)}).join('')+C_(12,12.3,2.3,rb),
 boss:F_('M2 5c1 3 3 4.5 6 4.5h8c3 0 5-1.5 6-4.5 .7 4.5-1.8 7.3-5 7.8L15 20l-1.5 1.5h-3L9 20l-2-7.2C3.8 12.3 1.3 9.5 2 5z',rp)+C_(9.4,12.5,1.2,'#1c130d')+C_(14.6,12.5,1.2,'#1c130d')+T_('M11 19v1.5M13 19v1.5','#1c130d',.9),
 ach:T_('M6 4.5C2.5 10.5 4 19.5 12 19.5S21.5 10.5 18 4.5','#a7a095',4)+C_(5.2,9,.8,'#1c130d')+C_(6.3,14,.8,'#1c130d')+C_(18.8,9,.8,'#1c130d')+C_(17.7,14,.8,'#1c130d')},
ff7:{
 cal:T_('M7 7h10M7 17h10',fs_,2.2)+[[6,7],[18,7],[6,17],[18,17]].map(([x,y],i)=>C_(x,y,4,'none',`stroke="${fs_}" stroke-width="1.3"`)+C_(x,y,2.9,[fm,fb,fe,'#f5dd6b'][i])+C_(x-.9,y-.9,.8,'#fff','opacity=".85"')).join(''),
 pad:F_('M20.5 2.5L21.5 7 10 18.5 5.5 14 17 2.5z',fs_)+F_('M20.5 2.5L21.5 7 10 18.5l-2.3-2.2z','#93a3bd')+T_('M3.5 13.5l7 7',fe,2.2)+T_('M6.5 17.5l-4 4',rb,2.6),
 year:T_('M3 3l7 7M8.5 2.5l5 5M2.5 8.5l5 5',fe,1.8)+C_(15,15,6.5,'#7e4326')+C_(15,15,6.5,'none',`stroke="${fe}" stroke-width="1.4"`)+C_(13,13.5,1.3,'#4f2816')+C_(17,16.5,1.7,'#4f2816'),
 user:F_('M20.5 2.5C12 3 5.5 8 4.5 17.5L3 21.5l2.5-2.3c7.500.8 13.5-3.5 15-16.7z',fs_)+T_('M4 20.5C8 14 12.5 9 19 4.5','#7f8fa9',1.2)+T_('M9 13.5l-3.2-.7M12 10.3l-3.5-1M9.5 15.5l5.500.2M13 11.8l5 .2','#7f8fa9',1),
 lol:F_('M9 2.500l3.800 1.700v11.300L20.500 15l-2.300 6H6.500l1.300-3V6.200z',fs_)+F_('M9 2.500l1.900 1.700v12.300L7.800 18V6.200z','#93a3bd')+C_(16.800,8.500,2.700,fm)+C_(16,7.600,.8,'#eafffa'),
 chess:F_('M12 2l7 6-7 14L5 8z',fm)+F_('M12 2l7 6h-4.3z','#a7fff0')+F_('M12 2L5 8h4.3z','#7eeedb')+F_('M9.3 8h5.4L12 22z','#25a88d')+F_('M14.7 8H19l-7 14z','#1a7f6c'),
 restore:F_('M12 2c.7 4 6.5 6 6.5 12 0 4.5-3 7.5-6.5 7.5S5.5 18.5 5.5 14c0-2.5 1.2-4 2.5-5.200.2 1.8 1 2.7 2 3C10 8.5 10.5 5 12 2z',fe)+F_('M12 10.5c.5 2.2 3 3 3 5.9 0 2-1.4 3.2-3 3.2s-3-1.2-3-3.2c0-2.4 2.3-3.4 3-5.9z','#ffe08a'),
 gear:F_(star(12,12,10,7.6,8),'#5f718c')+C_(12,12,5.8,'#26344a')+C_(12,12,4,fm)+C_(10.6,10.5,1.2,'#eafffa'),
 boss:T_('M5 3c3 5 4 11 3 18M11 2.5c3 5.5 4 12 3 19M17.5 4c2.5 4.5 3.3 10 2.5 16',fe,2.2),ach:C_(12,12,9,'#26344a')+C_(12,12,9,'none',`stroke="${fs_}" stroke-width="1.3"`)+F_(star(12,12,6.5,2.8),'#f5dd6b')},
acod:{
 cal:F_('M12 2.5L22 8v2H2V8z',ag)+F_('M4 11h2.7v7.5H4zM8.6 11h2.7v7.5H8.6zM12.7 11h2.7v7.5h-2.7zM17.3 11H20v7.5h-2.7z',ab)+F_('M2.5 19.2h19v2.3h-19z',ag)+C_(12,6.7,1.3,am),
 pad:F_('M12 3c5 0 8 3.5 8 8.5 0 4-1.5 6.5-3 9.5h-3.3v-6.5l1.8-3.2h-3l-.5 3-.5-3h-3l1.8 3.2V21H7c-1.5-3-3-5.5-3-9.5C4 6.5 7 3 12 3z',ab)+T_('M12 1.5c-4.5 0-8.5 2.5-9.5 8',tr,2.6)+T_('M12 4.5v7',ag,1.3),
 year:T_('M12 21C5.5 20 3 14 5.5 4.5M12 21c6.5-1 9-7 6.5-16.5','#6f8a3a',1.5)+[[5,6,-30],[4,10,-10],[4.7,14,15],[7,17.5,40]].map(([x,y,r])=>`<ellipse cx="${x}" cy="${y}" rx="1.5" ry="2.7" transform="rotate(${r} ${x} ${y})" fill="#8fae4a"/><ellipse cx="${24-x}" cy="${y}" rx="1.5" ry="2.7" transform="rotate(${-r} ${24-x} ${y})" fill="#8fae4a"/>`).join('')+C_(12,21,1.5,ag),
 user:F_('M4 4c5 1.5 11 1.5 16 0 .8 8-1.5 15-8 17.5C5.5 19 3.2 12 4 4z',am,`stroke="${ab}" stroke-width="1.3"`)+T_('M6.8 9.2c1.2-1.4 2.7-1.4 3.7 0M13.5 9.2c1-1.4 2.5-1.4 3.7 0',ak,1.5)+F_('M7.5 13h9c-.3 3-2 4.7-4.5 4.7S7.8 16 7.5 13z',tr),
 lol:F_('M5.500 3h8.600l-2.300 2.300v11.400h4.600l3.100-3.400V21H5.500l2.300-2.300V5.300z',ag)+T_('M9 5.800v11.800h7.500',ab,1.100)+T_('M15 9.500h4.500v-4h-3v2h1.500',ab,1.200),
 chess:F_('M4 4l3.5 2.2c2.8-1 6.2-1 9 0L20 4c.8 3 .8 6 0 9-.8 5-3.8 8-8 8s-7.2-3-8-8c-.8-3-.8-6 0-9z',ab)+C_(8.7,10.7,3.1,am)+C_(15.3,10.7,3.1,am)+C_(8.7,10.7,1.5,ak)+C_(15.3,10.7,1.5,ak)+F_('M10.8 13h2.4L12 15.8z',ag)+T_('M9.5 18.3c1.600.8 3.400.8 5 0',ag,1.1),
 restore:F_('M9 3h6v1.8h-.8c0 2.2 4.3 3.5 4.3 8 0 3.5-2.3 6-5 7.2V21h1.5v1h-6v-1h1.5v-1C7.8 18.8 5.5 16.3 5.5 12.8c0-4.5 4.3-5.8 4.3-8H9z',ab)+T_('M8.8 5C5.5 5 4.3 7 5.3 9.8M15.2 5c3.3 0 4.5 2 3.5 4.8',ab,1.5)+T_('M6 12.3h12M6.4 15h11.2',am,1.2),
 gear:[...Array(12)].map((_,i)=>`<path d="M12 1.5l1.3 3.8h-2.6z" fill="${i%2?ab:ag}" transform="rotate(${i*30} 12 12)"/>`).join('')+C_(12,12,5.6,ag)+T_('M9.5 14.2V9.8h5v4.4h-3v-2.2h1.2',ab,1.2),
 boss:T_('M12 22V9M5.5 3v5c0 2 1.5 3 3 3h7c1.5 0 3-1 3-3V3M12 3v8',ab,1.9)+F_('M3.8 4.5L5.5 1.5l1.7 3zM10.3 4.5L12 1.5l1.7 3zM16.8 4.5l1.7-3 1.7 3z',ab),ach:C_(12,12,9.3,ag)+C_(12,12,7.3,'none',`stroke="${ab}" stroke-width="1.1"`)+F_('M12 7c3 0 4.5 2.3 4 5-.4 2.5-2 4-4.5 4.500.3-1.200.2-2-.5-3-1.2-.2-2-1-2-2.3C9 9 10 7 12 7z',ab)}};
const ICONBASE={}; // the plain drawings the page came with
/* the icon set: 'menu' follows the game's own interface, 'colour' is the painted one, 'plain' the same line icons everywhere */
const iconStyle=()=>S?.config?.icons||'menu';
function applyIcons(set){
 const st=iconStyle();if(applyIcons.now===set+st)return;applyIcons.now=set+st;
 const defs=$('#icondefs')||(()=>{const s=document.createElementNS('http://www.w3.org/2000/svg','svg');s.id='icondefs';s.setAttribute('width',0);s.setAttribute('height',0);s.style.position='absolute';document.body.prepend(s);
  for(const y of document.querySelectorAll('symbol'))ICONBASE[y.id.slice(2)]=[y.getAttribute('viewBox'),y.innerHTML];
  document.querySelector('symbol')?.closest('svg').remove();for(const [k,v] of Object.entries(BASEICONS))ICONBASE[k]=['0 0 24 24',v];return s})();
 const T=(st==='plain'?null:st==='colour'?THEMEICONS[set]||THEMEICONS2[set]:THEMEICONS2[set])||{};
 defs.innerHTML=Object.entries(ICONBASE).map(([k,[vb,h]])=>T[k]?`<symbol id="i-${k}" viewBox="0 0 24 24">${T[k]}</symbol>`:`<symbol id="i-${k}" viewBox="${vb}">${h}</symbol>`).join('');
 document.body.classList.toggle('drawn',!!T.cal);document.body.classList.toggle('inked',st==='menu'&&!!T.cal)}

/* ---------- themes ---------- */
const ICOL={xmas:'#f4c04e',tet:'#e59a12',rdr2:'#d3352b',ff7:'#46dcbc',acod:'#ecc65a',e33:'#c9a766',sblade:'#ff8a3c'}; // the accent of each icon set
const THEMES={ // key: [name, scheme, what the browser frame shows, app whose art is used]
 dark:['Tối','dark','#0a101a'],light:['Sáng','light','#ffe08a'],auto:['Theo Windows','auto','#0a101a'],
 xmas:['Giáng sinh','dark','#0d2219'],tet:['Tết','light','#b3131f'],
 rdr2:['Red Dead Redemption 2','dark','#140b08','1174180'],ff7:['FINAL FANTASY VII REBIRTH','dark','#0a1733','2909400'],acod:["Assassin's Creed Odyssey",'dark','#07202b','812140'],
 e33:['Clair Obscur: Expedition 33','dark','#0c0b0d','1903340'],sblade:['Stellar Blade','dark','#0d0f11','3489700']};
const themeKey=()=>(REMOTE&&LS.get('theme',''))||S?.config?.theme||'dark';
function setTheme(k){
 if(REMOTE){LS.set('theme',k);applyTheme();if(view==='caidat')renderSettings();return}
 S.config={...S.config,theme:k};
 const go=()=>{applyTheme();if(view==='caidat')renderSettings();if($('#dlg').open)renderThemeDialog()}; // the old look fades into the new one
 if(document.startViewTransition&&moveOK())document.startViewTransition(go);else go();
 return api('/api/config',{...S.config,theme:k})}
function applyTheme(){
 let k=themeKey(),app='';if(k.startsWith('game:')){app=k.slice(5);k='game'}
 const d=THEMES[k],r=document.documentElement;if(!d&&k!=='game')k='dark';
 const plain=k==='dark'||k==='light'||k==='auto';app=app||THEMES[k]?.[3]||(plain?recentApp():'');const id=k+app+iconStyle();if(applyTheme.now===id)return;applyTheme.now=id;
 r.dataset.theme=k;applyIcons(k);
 $('meta[name=theme-color]').content=THEMES[k]?.[2]||'#0a101a';
 for(const v of ['--gh','--ga','--gc','--gc2'])r.style.removeProperty(v);
 document.body.classList.toggle('scened',!!(app||FEST[k]));document.body.classList.toggle('recent',plain&&!!app);setWalls(k,app);
 $('#sticker')?.remove();
 if(app){const im=new Image();im.id='sticker';im.alt='';im.src=art(app,'logo');im.draggable=false;im.onerror=()=>im.remove();im.onload=fitLogo;$('#top .wrap').append(im)}
 fall(k==='xmas'||k==='tet'||k==='e33'?k:'');
 if(k==='game')gameColours(app);
 if(applyTheme.up){if(view==='hoso')renderProfile();if(view==='lol'&&LD)renderLol();if(view==='covua'&&CD)renderChess()}applyTheme.up=true}
/* the logo gives way when the figures beside it need the room */
function fitLogo(){const im=$('#sticker');if(!im)return;const a=im.getBoundingClientRect();if(!a.width)return;let hit=false;const r=document.createRange();
 for(const e of document.querySelectorAll('#figs b,#figs span,#figs small,#top .hright .row,#live')){r.selectNodeContents(e);const b=r.getBoundingClientRect();if(b.width&&b.right>a.left-14&&b.left<a.right&&b.bottom>a.top+4&&b.top<a.bottom-4){hit=true;break}}
 im.style.visibility=hit?'hidden':''}
addEventListener('resize',fitLogo);
/* any other game: its own picture gives the colours */
async function gameColours(app){
 const set=c=>{const r=document.documentElement.style;r.setProperty('--gh',c[0]);r.setProperty('--ga',c[1]);r.setProperty('--gc',c[2])};
 try{const c=JSON.parse(LS.get('tc-'+app,'null'));if(c)return set(c)}catch(e){}
 const im=new Image();im.src=art(app,'hero');try{await im.decode()}catch(e){return}
 const cv=document.createElement('canvas');cv.width=64;cv.height=24;const x=cv.getContext('2d',{willReadFrequently:true});x.drawImage(im,0,0,64,24);
 const d=x.getImageData(0,0,64,24).data,h=new Array(24).fill(0),sum=new Array(24).fill(0);
 for(let i=0;i<d.length;i+=4){const r=d[i]/255,g=d[i+1]/255,b=d[i+2]/255,mx=Math.max(r,g,b),mn=Math.min(r,g,b),c=mx-mn;if(c<.12||mx<.18)continue;
  let q=mx===r?((g-b)/c+6)%6:mx===g?(b-r)/c+2:(r-g)/c+4;q*=60;const w=c*c;h[Math.floor(q/15)%24]+=w;sum[Math.floor(q/15)%24]+=q*w}
 const best=h.indexOf(Math.max(...h)),hue=h[best]?sum[best]/h[best]:210; // hsl hue of the strongest colour, and the strongest one far from it
 let b2=best,v2=-1;h.forEach((v,i)=>{const f=Math.min(Math.abs(i-best),24-Math.abs(i-best));if(f>=4&&v>v2){v2=v;b2=i}});
 const acc=v2>h[best]*.12?sum[b2]/h[b2]:hue,c=[hue.toFixed(0),acc.toFixed(0),h[best]>1?1:.4];LS.set('tc-'+app,JSON.stringify(c));if(themeKey()==='game:'+app)set(c)}

/* what falls: snow or petals. Small pieces moved by the browser's compositor, so the page itself does no work, and they stop while another window is in front */
function fall(kind){
 $('#fall')?.remove();if(!kind||matchMedia('(prefers-reduced-motion:reduce)').matches)return;
 const N=Math.min(70,Math.round(innerWidth/(kind==='e33'?64:26))),q=Math.random,c=document.createElement('div');c.id='fall';c.className=kind;c.setAttribute('aria-hidden','true');
 const col={xmas:['#fff','#fff','#fff'],tet:['#f58db3','#f9c74f','#fbd3e0'],e33:['#a3182c','#d8cfc0','#6d0f1d']}[kind];
 c.innerHTML=[...Array(N)].map(()=>{const r=1+q()*2.6,k=q(),d=(kind==='tet'?21:28)/(.55+q()),w=kind==='xmas'?r*2:r*4.6,h=kind==='xmas'?r*2:r*2.6;
  return `<i style="left:${(q()*100).toFixed(2)}%;width:${w.toFixed(1)}px;height:${h.toFixed(1)}px;background:${col[k<.55?0:k<.8?1:2]};opacity:${kind==='xmas'?(.35+k*.45).toFixed(2):.8};--r:${Math.round(q()*360)}deg;--x:${Math.round(12+q()*46)}px;animation-duration:${d.toFixed(1)}s,${(5+q()*7).toFixed(1)}s;animation-delay:-${(q()*d).toFixed(1)}s,-${(q()*9).toFixed(1)}s"></i>`}).join('');
 document.body.append(c)}

/* ---------- choosing a theme ---------- */
function themeCards(){
 const cur=themeKey(),sw={dark:['#0a101a','#6db3ff','#15365f'],light:['#fffefa','#ffcb33','#ffe28a'],auto:['linear-gradient(115deg,#fffefa 50%,#0a101a 50%)','#ffcb33','linear-gradient(115deg,#ffe28a 50%,#15365f 50%)'],xmas:['#10291f','#e0364a','#0a1c33'],tet:['#fff6e6','#c4161f','#a5101f']};
 return `<div class="tcards">${Object.entries(THEMES).map(([k,[n,,,app]])=>{const s=sw[k];const pl=!app&&!FEST[k]&&recentApp();return `<button type="button" class="tcard${pl?' tpl':''}" data-theme-set="${k}" aria-pressed="${cur===k}"><span class="tp" style="${app||FEST[k]?`background-image:url('${FEST[k]?`/pics/${k}0.webp`:`/api/art?app=${app}&kind=back&i=0&w=600`}'),linear-gradient(120deg,${{rdr2:'#8d1a14,#2a0c08',ff7:'#214b9c,#0d1d40',acod:'#c38c2f,#06131d',e33:'#8a7a5a,#0c0b0d',sblade:'#ff8a3c,#0d0f11',xmas:'#1d5b3c,#0a1c14',tet:'#c4161f,#5a0b10'}[k]})`:pl?`background:url('${art(pl,'hero')}') center 25%/cover,${s[0]}`:`background:${s[0]}`}">${app||FEST[k]?'':`<u style="background:${s[2]}"></u><u style="background:${s[1]}"></u>`}<span class="tic">${['cal','pad','gear'].map(i=>`<svg viewBox="0 0 24 24" style="color:${k==='light'?'#17141b':'#efe9ee'};--ic:${ICOL[k]||'currentColor'}">${(iconStyle()==='plain'?'':(iconStyle()==='colour'&&THEMEICONS[k]||THEMEICONS2[k])?.[i])||(ICONBASE[i]?.[0]==='0 0 24 24'?ICONBASE[i][1]:'')}</svg>`).join('')}</span></span><b>${esc(t(n))}</b></button>`}).join('')}</div>
 <div class="row small tother"><span>${t('Kiểu icon')}</span><div class="seg">${[['menu','Theo giao diện game'],['colour','Vẽ màu (bản cũ)'],['plain','Đơn giản']].map(([k,l])=>`<button type="button" data-iconset="${k}" aria-pressed="${iconStyle()===k}">${t(l)}</button>`).join('')}</div></div>
 <div class="row small tother"><span>${t('Khung profile')}</span>${frBtn().replace(' hb','')}</div>
 <label class="row small tother">${t('Theme từ game khác')} <select id="tgame"><option value="">${t('Chọn game…')}</option>${S.games.filter(g=>g.play.hours>=1&&!Object.values(THEMES).some(x=>x[3]===g.id)).sort((a,b)=>b.play.hours-a.play.hours).map(g=>`<option value="${g.id}"${cur==='game:'+g.id?' selected':''}>${esc(g.name)}</option>`).join('')}</select></label>`}
function renderThemeDialog(){$('#dlgbody').innerHTML=`<div class="row" style="justify-content:space-between"><h2 style="font-size:28px">${t('Theme')}</h2><button class="btn sm" id="tclose">${t('Đóng')}</button></div>${themeCards()}<div id="wman"></div>`;wallMan();$('#tclose').onclick=()=>$('#dlg').close()}
document.addEventListener('click',e=>{const b=e.target.closest('button');if(!b)return;
 if(b.dataset.themeSet)setTheme(b.dataset.themeSet);
 if(b.dataset.iconset){S.config={...S.config,icons:b.dataset.iconset};applyTheme();if(view==='caidat')renderSettings();if($('#dlg').open)renderThemeDialog();if(!REMOTE)api('/api/config',S.config)}
 if(b.id==='themebtn'){renderThemeDialog();$('#dlg').classList.add('wide');$('#dlg').showModal()}});
$('#dlg').addEventListener('close',()=>$('#dlg').classList.remove('wide'));
document.addEventListener('change',e=>{if(e.target.id==='tgame'&&e.target.value)setTheme('game:'+e.target.value)});
