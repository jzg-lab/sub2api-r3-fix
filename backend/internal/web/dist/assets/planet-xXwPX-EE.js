import{s as t,a}from"./system-kupBWGqB.js";import{d as n}from"./diffraction-Bizm851c.js";import{f as e}from"./sky-renderer-Dk3P8cwX.js";const o=`// Starship and Super Heavy, measured in stack lengths from the hot staging ring.
vec3 stainless(float x,float y,float light,float aa){
 float z=sqrt(sat(1.-x*x));
 float gleam=bell((x+.43-.15*light)/.135)+.46*bell((x-.75)/.108);
 vec3 steel=mix(vec3(.11,.161,.257),vec3(.85,.904,.93),sat(.34*z-.45*x+.85*gleam));
 float bands=fract((y+.038)*65.);
 float weld=1.-smoothstep(.025,.045+aa*54.,abs(bands-.5));
 return steel*(.87+.084*hash(floor((y+.038)*65.))-.19*weld)+vec3(.17,.34,.48)*pow(abs(x),5.);
}

vec3 plume(vec3 c,vec2 p,float burn,float heavy){
 if(burn<=0.||p.y<-.21||p.y>1.51)return c;
 float z=max(.0,p.y),r=abs(p.x);
 float radius=.029+.009*heavy;
 float width=radius+(.152+.034*heavy)*z;
 vec3 gas=tex(vec2(p.x*3.1,z*.77-1.27*t)+heavy*.31);
 float core=bell((mod(p.x+radius/3.,2.*radius/3.)-radius/3.)/(.006+.037*z));
 float filaments=bell((r/width+.29*(gas.r-.5))*.94)*(.57+.75*gas.b);
 float heat=exp(-z*4.58);
 vec3 vapor=vec3(.349,.456,.838)*bell(r/(width*1.59))*exp(-z*3.68)*gas.g;
 vec3 stream=mix(vec3(.64,.782,1.),vec3(1.,.47,.235),smoothstep(.0,.094,z))*filaments*heat;
 stream+=vec3(.84,.903,1.)*core*exp(-z*11.)*(1.-smoothstep(radius*.79,radius*1.17,r));
 float glow=exp(-length(vec2(r,p.y*.88))*20.);
 c+=burn*(smoothstep(-.009,.008,p.y)*(vapor+stream*1.32)+glow*vec3(.536,.679,.99));
 return c;
}

vec3 vehicle(vec3 c,vec2 p,bool ship,float burn,float aa,float light){
 float x=p.x,u=abs(x),y=p.y;
 float aft=ship?0.:.574;
 c=plume(c,p-vec2(0.,aft),burn,ship?0.:1.);
 if(u>.093+aa||y<(ship?-.436:-.008)-aa||y>aft+.009+aa)return c;
 float radius=.0356;
 vec3 metal=vec3(.66,.743,.85);
 float edge=.0;
 if(ship){
   // Swept forward and aft flaps, one side reflecting Earth and one in shadow.
   float front=max(max(-.354-y,y+.282),u-.034-.028*sat((y+.353)*18.));
   float back=max(max(-.146-y,y+.015),u-.034-.042*sat((y+.146)*12.));
   edge=min(front,back);
   float spar=bell((u-.041)/.0037)+.47*bell((u-.067)/.0074);
   vec3 wing=mix(metal*(.27+.65*spar),metal*(.097+.228*spar),step(.0,x));
   wing+=metal*(.329+.253*step(x,0.))*exp(-abs(edge)*219.);
   c=mix(c,wing,1.-smoothstep(-aa,aa,edge));
   float nose=sat(-(y+.294)/.139);
   radius*=sqrt(max(0.,1.-nose*nose*nose));
 }else{
   float fin=max(max(-y+.032,y-.076),u-.058);
   float grid=.19+.55*abs(sin(x*460.)*cos(y*570.));
   c=mix(c,metal*(.13+grid*.43+.41*exp(-abs(fin)*427.)),1.-smoothstep(-aa,aa,fin));
   radius+=.004*smoothstep(.492,.558,y);
 }
 float L=clamp(x/max(.003,radius),-1.,1.);
 float hull=max(u-radius,max((ship?-.433:.0)-y,y-aft));
 vec3 skin=stainless(L,y,light,aa);
 if(ship){
   float flank=smoothstep(.066,.214,L+.18*sin(.476*t)+y*.21);
   vec3 tile=vec3(.024,.043,.068)+vec3(.12,.197,.284)*pow(abs(L),4.);
   skin=mix(skin,tile,flank);
   if(y>-.042)skin*=.535;
   if(y>-.016)skin=mix(metal*.17,metal*.57,step(.36,fract(x*43.)));
 }else{
   if(y<.029)skin*=.27+.66*smoothstep(.37,.61,fract(x*147.));
   if(y>.521)skin*=.25+.28*step(.61,fract(x*138.));
   if(y>.066&&y<.517)skin+=metal*.294*bell((x+.011)/.0035);
   if(y>.168&&y<.341)skin*=1.-.59*bell((x-.014)/.004);
 }
 skin+=vec3(.338,.453,.82)*bell((y-aft)/.015)*burn;
 return mix(c,skin*light,1.-smoothstep(-aa,aa,hull));
}

vec3 staging(vec3 c,vec2 p,float age){
 float flash=smoothstep(-.28,-.012,age)*exp(-max(0.,age)*3.2);
 if(flash<.0004)return c;
 float r=length(p);
 if(r>1.2)return c;
 vec3 vapor=tex(vec2(abs(p.x)-age*.75,p.y)*1.48);
 float swirls=(vapor.b-.5)*.021;
 float front=.041+.439*max(age+.17,.0);
 float width=.013+.311*abs(p.x);
 float vent=bell((p.y-.38*abs(p.x)+swirls)/width)*bell((abs(p.x)-front)/(.054+.39*front));
 float wake=vent*(.19+.63*vapor.r)*smoothstep(-.20,.016,age);
 float radial=exp(-r*11.);
 float jet=exp(-abs(p.y-swirls*.38)*47.-abs(p.x)*9.)*(.49+vapor.b);
 return c+flash*(vec3(1.,.526,.205)*(1.82*jet+radial+wake*1.43)+vec3(.623,.782,1.)*radial);
}

// shortcut: compress flight time and enlarge the bodies for visibility at page scale.
vec2 track(float a){return rot(.055)*vec2(-cos(a),-.537*sin(a));}
vec2 along(vec2 delta,vec2 nose){
 return vec2(dot(delta,vec2(-nose.y,nose.x)),-dot(delta,nose));
}

// Invert the Earth texture projection for the recovery site at 26° N, 97.16° W.
vec2 recoverySite(){
 float lon=radians(-97.16)-earthLongitude();
 float lat=radians(26.);
 vec3 n=vec3(cos(lat)*sin(lon),-sin(lat),cos(lat)*cos(lon));
 n.yz=rot(-earthLatitude())*n.yz;
 return rot(tilt())*n.xy;
}

vec3 earthOrbit(vec3 c,vec2 pos){
 float age=t-4.42;
 if(age>=16.)return c;
 const float atStage=.194,speed=.111,height=1.052;
 float dt=max(0.,age);
 float a=atStage+speed*age+.041*(dt-1.1*(1.-exp(-dt/1.1)));
 float R=discRadius()*scalePx();
 float size=clamp(25./R,.086,.114);
 float aa=.68/(size*R);
 vec2 fwd=normalize(track(a+.5*PI));
 vec2 dock=track(a)*(height-.008*smoothstep(0.,4.,-age)+.021*smoothstep(0.,7.,dt));
 vec2 ship=along(pos-dock,fwd)/size;
 float depth=1.-.84*smoothstep(2.,16.,dt);
 float light=1.-.53*smoothstep(1.2,2.85,a);
 float burn=smoothstep(-.23,.0,age)*(1.-smoothstep(6.52,8.68,age));
 if(abs(ship.x)<.74&&abs(ship.y)<1.84){
   float visible=1.-smoothstep(12.4,16.,age);
   c=mix(c,vehicle(c,ship/depth,true,burn,aa/depth,light),visible);
 }
 if(age<10.){
   float u=dt*.1;
   vec2 tangent=track(atStage+.5*PI);
   vec2 nose=normalize(tangent);
   vec2 start=height*track(atStage)-.287*size*nose;
   vec2 site=recoverySite();
   // The burn reverses the downrange motion. Touchdown is stationary relative to the ground.
   vec2 mass=mix(start,site,smoothstep(0.,1.,u))
      +height*speed*tangent*dt*sq(1.-u)-vec2(.085,.018)*16.*sq(u*(1.-u));
   if(age<=0.)mass=dock-.287*size*fwd;
   float flip=smoothstep(.1,2.47,dt);
   vec2 up=age<0.?fwd:normalize(mix(rot(-3.13*flip)*nose,normalize(site),smoothstep(3.7,7.6,dt)));
   float dist=1.-.94*smoothstep(.0,1.,u);
   vec2 booster=along(pos-mass,up)/(size*dist)+vec2(0.,.287);
   float throttle=1.-.81*smoothstep(-.71,-.27,age)-.19*smoothstep(.03,.43,age);
   throttle+=.86*smoothstep(2.01,2.41,dt)*(1.-smoothstep(3.76,4.61,dt));
   throttle+=.61*smoothstep(7.05,8.06,dt)*(1.-smoothstep(9.52,10.,dt));
   if(abs(booster.x)<.69&&abs(booster.y)<2.21){
     c=mix(c,vehicle(c,booster,false,throttle,aa/dist,1.-.29*flip),1.-smoothstep(.876,1.,u));
   }
   if(dt>5.86){
     float flame=bell(length(pos-mass)*R/1.64)*smoothstep(5.86,7.8,dt)*(1.-smoothstep(9.50,10.,dt));
     c+=vec3(1.,.66,.28)*flame;
   }
   c=staging(c,ship,age);
 }
 return c;
}
// Latitude and longitude of a visible point, with camera above the equator.
// Use continuous gradients across the date line so mipmaps never draw a seam.
vec2 geographic(vec3 n,float lon){
 n.yz=rot(earthLatitude())*n.yz;
 return globeUV(n,lon);
}
vec3 earth(vec2 q,vec3 bg){
 const float R=earthRadius;
 vec2 st=q/R;
 float r=length(st), h=r-1.;
 if(h>.19)return bg;
 vec3 sun=localSun();
 vec3 N=vec3(st,sqrt(sat(1.-r*r)));
 float mu=dot(N,sun), eye=N.z;
 float lon=earthLongitude();
 vec2 uv=geographic(N,lon);
 vec2 dx=dFdx(uv),dy=dFdy(uv);
 dx.x-=floor(dx.x+.5);dy.x-=floor(dy.x+.5);
 vec3 col=bg;
 vec3 air=vec3(.116,.468,1.);
 float lit=smoothstep(-.17,.23,mu);
 float day=sqrt(max(0.,.5*(mu+sqrt(mu*mu+.002))));
 float aa=.84/(scalePx()*R*zoom());
 if(h<aa){
   vec3 ground=textureGrad(oceanMap,uv,dx,dy).rgb;
   float blue=smoothstep(.074,.185,ground.b-ground.r)*(1.-smoothstep(.158,.35,ground.g));
   float sunlit=pow(max(0.,.5*(mu+sqrt(mu*mu+.0013))),.57);
   // One thin shell, an independent wind speed and a projected shadow along the solar ray.
   vec3 above=N+.00168*vec3(0.,0.,1.)/max(.10,eye);
   vec3 hitCloud=N+.0020*sun/max(.20,mu);
   float wind=lon-.121-.00131*t+.004*sin(uv.y*13.+.08*t);
   vec2 at=geographic(normalize(above),wind);
   vec2 shadow=geographic(normalize(hitCloud),wind);
   // Wind carries the same small eddies across the cloud tops and their shadows.
   vec2 scale=vec2(10.,5.);
   vec3 puffs=textureGrad(noiseMap,at*scale,dx*scale,dy*scale).rgb;
   scale*=3.2;
   vec3 eddies=textureGrad(noiseMap,at*scale+.003*puffs.gb,dx*scale,dy*scale).rgb;
   vec2 drift=.0028*(puffs.gb-.5)+.0011*(eddies.rg-.5);
   float water=textureGrad(weather,at+drift,dx,dy).r;
   float block=textureGrad(weather,shadow+drift,dx*1.35,dy*1.35).r;
   float polar=smoothstep(.417,.497,abs(uv.y-.5));
   water=mix(water,.39,polar); block=mix(block,.39,polar);
   ground=mix(ground,vec3(.728,.787,.85),polar);
   float wisps=puffs.r-.5+.48*(puffs.b-.5)+.42*(eddies.b-.5);
   float cloud=smoothstep(.046,.84,water+1.06*wisps*water*(1.-polar));
   float opacity=mix(cloud,1.,.40*cloud*(1.-eye));
   float night=textureGrad(cities,uv,dx,dy).r;
   float lamps=textureLod(cities,uv,2.).r;
   vec3 evening=vec3(1.,.691,.335)*(1.98*night+lamps*1.11)*(1.-smoothstep(-.29,.047,mu));
   evening*=1.-.79*opacity;
   vec3 sea=ground*vec3(.44,.91,1.08);
   vec3 land=mix(ground*vec3(.97,.98,.985),sea,blue);
   vec3 ambient=vec3(.017,.041,.093);
   vec3 surface=land*(.015+1.08*sunlit)*(1.-.51*block);
   vec3 halfVector=normalize(sun+vec3(0.,0.,1.));
   float glint=sat(dot(halfVector,N));
   float sheen=.51*pow(glint,273.)+.132*pow(glint,46.);
   surface+=vec3(1.,.93,.79)*blue*sheen*lit*(1.-.81*block);
   vec3 cloudTop=vec3(.96,.982,1.)*(.038+1.12*sqrt(sat(mu+.014)))*(.807+.204*water+.32*(water-block)+.279*wisps*(1.-polar));
   vec3 atmosphere=vec3(.24,.50,1.0)*(.33+.51*day);
   float path=.104+.67*pow(1.-eye,2.59);
   col=mix(surface,cloudTop,opacity)+evening;
   col=mix(col,atmosphere*lit,path)+ambient*(.155+1.24*day);
   col+=vec3(.274,.139,.041)*bell((mu+.019)/.131)*(.26+.75*water);
   col+=air*(.34*exp(h*32.)+.23*exp(h*125.))*lit;
   col=mix(col,bg,smoothstep(-aa,aa,h));
 }
 float height=abs(h);
 float intensity=sat(.09+1.35*mu);
 col+=air*intensity*(.63*exp(-height*164.)+.117*exp(-height*47.)+.049*exp(-height*17.));
 col+=vec3(.80,.91,1.)*day*.72*exp(-height*377.);
 return col;
}

vec3 renderBody(vec2 q,vec2 pos,vec2 pixel,vec3 bg){
 vec3 c=earth(q,bg*.44);
 return earthOrbit(c,(pos-center())/discRadius());
}
`,s=`// Two inclined shells. Each plane is offset in longitude and orbital phase.
out vec3 shade;
flat out float kind;
out float flare;
out vec2 glowAxis;
void main(){
 int row=gl_VertexID/72;
 float plane=float(row%24);
 float i=float(gl_VertexID%72);
 bool outer=row>=24;
 float radius=outer?1.072:1.047;
 float inc=radians(outer?53.:43.);
 float node=TAU*(plane+(outer?.5:0.))/24.-.202*orbit.x;
 float speed=.056*inversesqrt(radius*radius*radius);
 float a=speed*t+TAU*(i+float(row)*(11./24.))/72.;
 // Equatorial frame projected with the same view as the terrain.
 vec3 start=vec3(0.,0.,1.),tangent=vec3(cos(inc),-sin(inc),0.);
 vec3 n=start*cos(a)+tangent*sin(a),v=tangent*cos(a)-start*sin(a);
 n.xz=rot(-node)*n.xz; v.xz=rot(-node)*v.xz;
 n.yz=rot(-earthLatitude())*n.yz; v.yz=rot(-earthLatitude())*v.yz;
 n.xy=rot(tilt())*n.xy; v.xy=rot(tilt())*v.xy;
 vec3 p=n*radius,sun=sunAtEye();
 // Occultation and the Earth's shadow are independent.
 float seen=p.z<0.?smoothstep(.999,1.003,length(p.xy)):1.;
 if(dot(p,sun)<0.)seen*=smoothstep(.985,1.018,length(cross(p,sun)));
 float seed=hash(float(gl_VertexID)+22.);
 // Track the sun with a small attitude change, then reflect toward the viewer.
 float pitch=(outer?.826:-.772)+.176*sin(.135*t+node*2.)+.059*(seed-.5);
 vec3 normal=n*cos(pitch)+v*sin(pitch);
 vec3 halfway=normalize(sun+vec3(0.,0.,1.));
 float glint=seen*smoothstep(.959,.998,dot(normal,halfway));
 if(glint<.003){gl_Position=vec4(2.,2.,0.,1.);gl_PointSize=1.;return;}
 // Neighboring panels cross the reflection angle a little apart.
 float lobe=sin(t*(1.1+.24*cos(node*3.))+node*5.+i*.316+.36*seed);
 float flash=glint*bell(3.78*lobe);
 vec2 uv=vec2(focus,viewY)+(center()-mid+p.xy*discRadius())*scalePx()/res;
 gl_Position=vec4((2.*uv-1.)*vec2(1,-1),0.,1.);
 gl_PointSize=max(3.1,2.03*scalePx())*(1.+.335*flash);
 shade=vec3(.675,.836,1.)*(.465*glint+1.26*flash)*(.79+.37*seed);
 kind=0.;flare=0.;glowAxis=vec2(1.,0.);
}
`,l="/assets/terra-DVjXeXCp.webp",i="/assets/weather-qeeVtHNw.webp",r="/assets/cities-BHoXDjfk.webp",c="/assets/terra-hd-pfwJr5oO.webp",d="/assets/weather-hd-BqUSq0UA.webp",p="/assets/cities-hd-DF__Pqcj.webp",u={hdMaps:{noiseMap:e,oceanMap:c,weather:d,cities:p},maps:{noiseMap:e,oceanMap:l,weather:i,cities:r},shared:t,surface:a+o,points:{vertex:s,fragment:n,count:3456}};export{u as default};
