import{d as e}from"./deep-Cw8HApFQ.js";import{f as n}from"./filaments-3uzS250y.js";import{s as a}from"./stellar-CeZgB6ow.js";const t=`uniform float dayMix;
float flyby(float t){return exp(-sq((t-1.53)/1.31))*smoothstep(0.,.57,t);}
// View from an outer arm. The same camera basis projects the stars and
// traces the ray through the emitting layers, from the far side to the eye.
float bank(){return panel==2?-1.205:panel==1?-.218:-.193-.049*lowWindow()+.039*gaze.y;}
float focalG(){return panel==2?.503:panel==1?1.68:mix(1.083,.596,lowWindow());}
// In screen coordinates the arms wind clockwise outward, trailing the rotation.
float phaseG(){return .438+(panel>0?.033:.009)*time+sweep-.092*gaze.x;}
float pitchG(){return (panel==2?.625:panel==1?.322:.316)+.077*gaze.y+.009*sin(.13*time);}
float crossingG(){return flyby(wave)*(1.-smoothstep(2.25,3.58,wave));}
float cameraG(){return (panel==1?1.53:panel==2?2.03:1.098)-.054*crossingG();}
vec2 nucleus(){
 if(panel==2)return vec2(focus,viewY);
 return (panel>0?vec2(focus,viewY):vec2(mix(.538,.504,lowWindow()),mix(.383,.382,lowWindow())))+
   gaze*vec2(.017,.012)+.004*vec2(sin(.15*time),sin(.17*time+.43));
}
vec2 starlight(vec3 sensor){
 return nucleus()+turn(bank())*sensor.xy*focalG()/(sensor.z*vec2(widthView(),1.));
}
float winding(float r){
 return (panel==1?5.47:panel==2?3.37:2.69)*log(1.+7.7*r);
}
float spiralPhase(vec2 gal,float r){
 return atan(gal.y,gal.x)-winding(r);
}
float warpG(vec2 gal,float angle,float r){
 return (.034*gal.x-.029*gal.y)*smoothstep(.24,.87,r)+
        smoothstep(.051,.229,r)*(.0117*sin(2.*angle+.73)+.009*cos(4.*gal.x+gal.y));
}
`,r=`out vec4 rendered;
// Intersect a tilted, warped disk at several heights. The thin core of
// each arm is surrounded by a much thicker stellar halo.
vec3 deepField(vec2 uv,vec2 ray,vec3 cirrus){
 float s=pitchG(),c=sqrt(1.-s*s);
 float camera=cameraG();
 float den=s+ray.y*c;
 float radius=length(ray*vec2(1.,1.19));
 vec3 base=vec3(.005,.007,.021)+vec3(.063,.102,.221)*cirrus.r*cirrus.b;
 vec3 core=vec3(1.,.926,.863)*(.69*exp(-radius*6.91)+.87*exp(-radius*17.));
 core+=vec3(1.,.97,.94)*1.89*exp(-length(ray)*71.);
 if(panel==2)core*=.68;
 float rise=smoothstep(-.058,.079,ray.y);
 vec3 light=base+core*rise;
 if(den<.065)return base+core;
 mat2 plane=turn(phaseG());
 vec2 mid=vec2(ray.x*s,ray.y)*camera/den;
 vec2 stepH=vec2(ray.x,ray.y*s-c)/den;
 vec2 ref=plane*mid;
 float r0=length(ref);
 float jitter=rand2(floor(uv*size))-.5;
 float lift=warpG(ref,spiralPhase(ref,r0),r0);
 float spacing=.0104+.0076*exp(-r0*4.6)+.0027*smoothstep(.56,.99,r0);
 for(int j=0;j<9;j++){
   float layer=4.-float(j)+.25*jitter+.35*(cirrus.b-.5);
   float h=lift+layer*spacing;
   vec2 gal=plane*(mid+stepH*h);
   float r=length(gal);
   if(r>1.32)continue;
   float a=spiralPhase(gal,r);
   float z=(h-warpG(gal,a,r))/spacing;
   float envelope=1.-smoothstep(.84,1.32,r);
   vec3 field=textureLod(spiral,clamp(.5+.50*gal,vec2(.003),vec2(.997)),panel==0?0.:1.).rgb;
   vec2 st=.5+gal*vec2(1.52,1.18)+vec2(.229,-.565)*h;
   st+=.009*(field.gb-.5);
   vec3 n=textureLod(lanes,st,0.).rgb;
   vec3 knots=textureLod(lanes,st*3.16+.031*n.rg,0.).rgb;
   float thread=sin(a+.174*(n.g-.5)+.046*(knots.b-.5));
   float arm=bell(thread/(panel==1?.403:.33))*smoothstep(.058,.215,r);
   float young=bell(z*.553)*arm*(.226+.862*field.b+.908*sq(n.g));
   float grain=.42*n.r+.32*n.b+.46*knots.g;
   float clumps=smoothstep(.14,.96,grain);
   float opacity=(.062+1.26*field.g+1.03*bell((thread-.28)/.201))*
      (.081+2.32*sq(clumps))*bell(z*.77)*smoothstep(.015,.21,r)*envelope;
   vec3 clear=exp(-opacity*vec3(1.12,1.32,1.57));
   vec3 older=mix(vec3(1.,.848,.753),vec3(.397,.534,.825),smoothstep(.076,.376,r));
   float stars=(.040+.201*field.r)*bell(z*.37);
   float grainLight=(.46+1.28*sq(n.b))*(.341+.88*knots.r);
   vec3 radiance=older*stars+vec3(.258,.421,.808)*young;
   radiance+=vec3(.367,.523,.87)*arm*bell(z*.92)*sq(clumps)*.28;
   light=light*clear+radiance*grainLight*envelope*mix(clear,vec3(1.),.56);
 }
 light+=core*(1.-rise);
 // A dense internal dust lane on the near edge of each arm
 // blocks the bulge behind it and receives the light of young clusters.
 vec2 fgPos=plane*(mid+lift*stepH);
 float fgR=length(fgPos);
 if(fgR<1.17){
   vec3 filament=textureLod(lanes,fgPos*1.82+.057*cirrus.rg,.0).rgb;
   vec3 ridge=textureLod(lanes,fgPos*4.7+.006*filament.gb,.0).rgb;
   float dust=smoothstep(.229,.91,.63*filament.r+.52*ridge.b);
   float theta=spiralPhase(fgPos,fgR)+.21*(filament.g-.5);
   float arm=bell(sin(theta)/.255);
   float gas=bell(sin(theta-.253)/.219);
   float gain=smoothstep(.039,.29,fgR)*(1.-smoothstep(.85,1.17,fgR));
   light*=exp(-vec3(.97,1.15,1.34)*gain*(.29+1.68*gas)*dust*dust);
   light+=vec3(.334,.551,.922)*gain*arm*(panel==1?.195+.918*dust*dust:.10+.756*dust*dust)*(.48+filament.g);
   if(panel==0){
     // Fine dust follows the same warped surface as the near arm.
     float footprint=8.*float(textureSize(lanes,0).x)*s*camera/(size.y*focalG()*den);
     vec3 grains=textureLod(lanes,fgPos*8.+.008*ridge.gb,max(0.,log2(footprint)-.45)).rgb;
     float knots=smoothstep(.478,.791,.39*grains.g+.4*ridge.b+.21*filament.r);
     light+=gain*arm*knots*knots*vec3(.337,.497,.683);
     light*=1.-.54*gain*gas*dust*grains.b;
   }
   if(panel==1){
     float veil=bell(sin(theta+.61+.52*(filament.g-.5))/.274);
     float knots=smoothstep(.41,.78,ridge.g*.67+filament.b*.44);
     light+=vec3(.386,.53,.943)*gain*veil*(.12+knots*.59);
     light+=vec3(.73,.46,.52)*gain*arm*knots*knots*.49;
   }
   light+=vec3(.084,.147,.285)*gain*dust*(.56+.49*filament.g);
 }

 // Nearby lanes cross the field at a different depth from the core.
 vec2 front=.26+.57*ray+.027*gaze;
 vec3 fg=textureLod(lanes,front*vec2(.534,1.37),.0).rgb;
 float cold=smoothstep(.033,.40,ray.y)*smoothstep(.245,.878,fg.b+.22*(fg.g-.5));
 light*=exp(-cold*vec3(.82,.88,1.07));
 return light;
}
void main(){
 vec2 uv=gl_FragCoord.xy/size;
 uv.y=1.-uv.y;
 vec2 ray=turn(-bank())*((uv-nucleus())*vec2(widthView(),1.))/focalG();
 vec3 cirrus=textureLod(lanes,(ray+.08*gaze)*vec2(.241,.35)+.39,1.).rgb;
 vec3 c=deepField(uv,ray,cirrus);
 float v=length(uv-.5);
 c*=1.-.20*smoothstep(.38,.76,v);
 vec3 result=soften(c);
 if(panel==1 && dayMix>0.){
   // The same starlight illuminates a blue dust halo against the daytime sky.
   float r=length(ray*vec2(1.,2.81));
   float depth=1.-smoothstep(.19,1.04,r+.071*(cirrus.g-.5));
   vec3 sky=mix(vec3(.54,.64,.84),vec3(.034,.071,.16),depth);
   vec3 light=sky+vec3(1.,.946,.89)*(1.-exp(-1.23*c));
   light+=vec3(.149,.08,.032)*bell(r/.12);
   vec3 day=mix(vec3(1.),light,sqrt(depth));
   result=mix(result,day,smoothstep(0.,1.,dayMix));
 }
 rendered=vec4(result,1.);
}
`,s=`out vec3 shade;
flat out float kind;
out float flare;
out vec2 glowAxis;
void main(){
 // Skip the fly-through foreground in the narrow rail.
 const float foreground=7351.;
 float i=float(gl_VertexID)+(panel==2?foreground:0.);
 float a=rand(i+8.),b=rand(i*1.7+113.),c=rand(i+113.37),d=rand(i*17.53+2.7),v=rand(i*3.1+9.1);
 float pixel=size.y/sceneHeight();
 vec2 p=vec2(0.);
 float radius=1.;
 kind=0.; flare=0.;glowAxis=vec2(1.,0.); shade=vec3(0.);

   // Disk coordinates in units of the spiral radius. Near stars have
   // genuine perspective and a proper motion distinct from the nucleus.
   vec2 key=vec2(mod(i,313.),floor(i/313.));
   a=rand2(key+31.1); b=rand2(key.yx+73.36); c=rand2(key+41.25);
   d=rand2(key.yx+23.28); v=rand2(key+99.7);
   float ring=.022+.979*sqrt(a);
   float theta=PI*mod(i,2.)+winding(ring)+(b+c-1.)*.66;
   if(i<34300.)theta=TAU*c;
   if(i<20400.)ring*=.69*a;
   vec2 gal=ring*vec2(cos(theta),sin(theta));
   float h0=warpG(gal,spiralPhase(gal,ring),ring);
   h0+=(rand2(key+11.26)+rand2(key.yx+43.88)+b-1.5)*(.096+.105*exp(-5.*ring));
   vec2 point=turn(-phaseG())*gal;
   float s=pitchG(),ct=sqrt(1.-s*s);
   vec3 star=vec3(point.x,point.y*s+h0*ct,cameraG()-point.y*ct+h0*s);
   float halo=1.-step(foreground,i);
   float gain=1.;
   if(halo>.5){
     float z=.124+1.43*c*c;
     star=vec3((vec2(a,b)-.5)*vec2(3.96,2.31)*z,z);
     star.xy+=vec2(.016*sin(.087*time+TAU*d),.004*cos(.131*time+TAU*b))-.022*gaze;
   }
   if(i<2370.){
     float pass=fract(c-time*.012-.024*crossingG());
     float depth=.057+.294*pass;
     star=vec3((vec2(a,b)-.5)*vec2(.722,.381)-gaze*.024,depth-.019*crossingG());
     gain=smoothstep(.01,.224,pass)*(1.-smoothstep(.833,1.,pass));
   }
   float depth=star.z;
   vec2 screen=starlight(star);
   if(depth<.036||any(greaterThan(abs(screen-.5),vec2(.528)))){
     gl_Position=vec4(2.,2.,0.,1.);gl_PointSize=1.;return;
   }
   float flareSeed=rand2(key+51.91);
   float pulse=pow(sin01(time*(.71+1.17*v)+91.*flareSeed),11.);
   if(wave>=0.)pulse+=1.53*bell((wave-.33-flareSeed*1.51)/.356)*smoothstep(.0,.37,wave);
   vec3 warmStar=vec3(1.,.842,.719);
   vec3 iceStar=mix(vec3(.337,.572,1.),vec3(.843,.90,1.),smoothstep(.065,.41,d));
   vec3 tint=mix(iceStar,warmStar,smoothstep(.73,.989,d));
   float dist=clamp(.66/depth,.51,3.18);
   float mag=pow(v,13.);
   float powerStar=(.132+.314*rand(i*1.91)+1.13*mag)*(1.+.72*pulse);
   float extinction=exp(-1.03*max(0.,depth-.244)*bell(h0/.104));
   float pixelScale=panel>0?clamp(size.y/(panel==2?1570.:690.),.48,1.82):clamp(size.y/866.,.76,2.55);
   float pin=(1.66+mag*2.2+.32*pulse)*sqrt(dist);
   shade=tint*powerStar*extinction;
   radius=max(2.25,pin*pixelScale);
   shade*=min(1.,sq(pin*pixelScale/radius));
   if(panel>0&&halo<.5)shade*=panel==2?mix(.34,1.17,smoothstep(.0,.18,ring)):1.42;
   if(v>(panel>0?.9937:.9968)||halo>.5&&v>.978){
     kind=4.;
     flare=.22+.58*pulse;
     float giant=step(.81,flareSeed);
     radius=(13.+14.*mag+9.*pulse+giant*23.)*sqrt(dist)*pixelScale;
     tint=mix(vec3(.35,.537,1.12),tint,smoothstep(.254,.495,d));
     shade=tint*(.51+.28*mag+.37*pulse)*mix(.84,1.05,halo);
     if(giant>0.&&d<.71)shade=vec3(.431,.645,1.31)*(.91+.53*pulse);
   }
   if(panel>0&&kind>3.5){
     radius*=1.11;
     flare*=1.23;
     shade*=mix(1.09,.94,dayMix);
   }
   if(halo<.5)shade*=.69+.41*smoothstep(-.034,.027,-h0);
   shade*=gain*smoothstep(.036,.066,depth);
   if(i<2370.&&kind<.5){
     vec2 tail=(screen-nucleus())*vec2(widthView(),1.);
     glowAxis=tail/max(.0001,length(tail)); kind=2.;
     flare=1.+clamp(length(tail)*.084/max(.041,depth),.12,1.32);
     radius*=1.+.47*(flare-1.);
   }
   gl_Position=vec4((screen*2.-1.)*vec2(1.,-1.),0.,1.);
   gl_PointSize=clamp(radius,1.,82.);
}
`,l=`#version 300 es
precision highp float;
in vec3 shade;
flat in float kind;
in float flare;
in vec2 glowAxis;
out vec4 rendered;
void main(){
 vec2 uv=gl_PointCoord*2.-1.;
 float d=dot(uv,uv);
 vec3 color=shade*exp(-d*4.4);
 if(kind==2.){
   vec2 a=vec2(dot(uv,glowAxis),dot(uv,vec2(-glowAxis.y,glowAxis.x))*flare);
   color=shade*exp(-dot(a,a)*4.4);
 }else if(kind>3.5){
   float spark=1.67*exp(-d*322.);
   float haze=.54*exp(-d*73.)+.21*exp(-d*12.)+.058*exp(-d*4.);
   vec2 p=abs(uv);
   float diffraction=exp(-sqrt(d)*4.4-min(p.x,p.y)*61.);
   color=shade*(spark+haze+1.07*diffraction*flare)+.46*spark;
 }
 rendered=vec4(color,1.);
}
`,i="/assets/lanes-B65dZ-6f.webp",d={maps:{flecks:n,lanes:i,spiral:a},shared:e+t,surface:r,points:{vertex:s,fragment:l,count:97800}};export{d as default};
