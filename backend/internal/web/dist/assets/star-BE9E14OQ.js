import{d as e}from"./deep-Cw8HApFQ.js";import{d as n}from"./diffraction-Bizm851c.js";import{f as t}from"./filaments-3uzS250y.js";import{d as s}from"./dust-BcBy9lr0.js";const o=`vec3 spectrum(float x){
 vec3 v=max(vec3(.0),vec3(1.74*x,1.04*pow(max(x,0.),1.4),.45*x*x));
 return v;
}
const vec2 starPos=vec2(0.,394.);
const float sr=292.;
float loopAge(float onset){
 return panel>0?mod(wave-onset,5.):wave-onset;
}
float burstAt(float t){
 float charge=.5*smoothstep(.0,.41,t);
 float flash=smoothstep(.63,.81,t)*(.45+.38*bell((t-.9)/.28));
 return (charge+flash)*(1.-smoothstep(1.31,4.65,t))*(panel>0?1.:1.-smoothstep(3.93,4.83,wave));
}
// Longitude, onset, half span and apex height in the local solar frame.
vec4 activeRegion(int i){
 const vec4 region[7]=vec4[7](
  vec4(.045,.0,15.6,19.3),vec4(-.144,.43,13.8,10.6),vec4(.132,.29,8.3,8.9),
  vec4(-.237,.92,7.3,6.2),vec4(.249,1.19,9.4,7.1),
  vec4(0.,.55,9.7,8.7),vec4(0.,.12,7.4,6.3));
 vec4 site=region[i];
 if(panel>0){
   // Offsetting the active longitudes leaves smaller, quieter loops after a major release.
   const vec4 arc[7]=vec4[7](
     vec4(.195,0.,31.,32.),vec4(-.005,.78,17.,13.),vec4(.36,.07,11.,11.),
     vec4(-.15,2.61,14.,15.),vec4(.309,1.59,10.,17.),
     vec4(.128,2.63,21.,23.),vec4(.26,3.7,12.,14.));
   site=arc[i];
   if(panel==2){
     site.x-=.195;
     site.zw*=vec2(.93,.872);
   }
   return site;
 }
 float field=widthView()*sceneHeight();
 float scale=min(1.,field/222.);
 site.x=site.x*scale+(.474-focus)*field/sr;
 if(i==2)site.x+=.047*(1.-scale);
 if(i>=5)site.x=asin(clamp(((i==5?0.:1.)-focus)*field/sr,-.582,.623));
 site.zw*=mix(.72,1.,scale);
 return site;
}
float loopDirection(int i){return (i==0||i==4||i==5)?1.:-1.;}
float solarPan(){return .046*sin(.096*time)+.071*gaze.x;}
// Two rising currents deflect the same sightline for the limb and the loops.
vec2 heatHaze(vec2 q){
 float d=length(q)-sr;
 if(d>29.)return vec2(0.);
 vec2 ray=vec2(q.x,-d);
 vec3 eddy=textureLod(flecks,ray*vec2(.0042,.0048)+time*vec2(.024,.136),3.).rgb-.48;
 vec2 wisp=textureLod(flecks,ray*vec2(.013,.012)+.042*eddy.br+time*vec2(-.041,.184),2.).gb-.49;
 vec2 shift=vec2(7.3,5.32)*eddy.gr+vec2(2.3,1.55)*wisp;
 return shift*(1.-.47*bell(d/9.))*(1.-smoothstep(2.,29.,d));
}
// Orthonormal frame of a magnetic loop. Positive latitude faces the eye.
mat3 loopFrame(int i,float lon){
 const vec2 pose[7]=vec2[7](vec2(.112,.38),vec2(.488,-.72),vec2(-.058,-.39),
                           vec2(.112,.42),vec2(.333,.76),vec2(-.034,-.36),vec2(.044,-.6));
 float lat=pose[i].x;
 vec2 az=vec2(cos(lon),sin(lon));
 vec3 east=vec3(az,0.);
 vec3 normal=vec3(az.y,-az.x,0.)*cos(lat)+vec3(0.,0.,sin(lat));
 vec3 along=east*cos(pose[i].y)+cross(normal,east)*sin(pose[i].y);
 mat3 axes=mat3(along,normal,cross(normal,along));
 mat2 spin=turn(-solarPan());
 mat2 pitch=turn(-.071*gaze.y);
 for(int j=0;j<3;j++){
   axes[j].xz=spin*axes[j].xz;
   axes[j].yz=pitch*axes[j].yz;
 }
 return axes;
}
`,a=`out vec4 rendered;
vec3 stars(vec2 p,float scale,float strength){
 vec2 k=floor(p/scale),uv=fract(p/scale);
 float rnd=rand2(k);
 vec2 e=(uv-(.1+.8*vec2(rand(773.*rnd),rand(21.+457.*rnd))))*scale;
 float m=dot(e,e), seed=rnd*rnd*rnd;
 return mix(ice,vec3(1.,.82,.67),rand(rnd*142.))*strength*seed*seed*(exp(-m*2.6)+.094*exp(-m*.23));
}
vec3 space(vec2 p){
 vec2 tilt=turn(.36)*p;
 vec2 celestial=vec2(.31,.47)+p/vec2(1410.,1198.);
 vec3 cloud=textureLod(dust,celestial,1.).rgb;
 float milky=bell((tilt.y+34.)/135.);
 return cloud*(.21+.33*milky)+stars(p+17.,16.,.35)+stars(p+83.,7.5,.16)+stars(p+56.,36.,.55);
}
vec3 prominences(vec2 p){
 vec2 q=p-starPos;
 float d=length(q)-sr;
 float a=atan(q.x,-q.y);
 vec2 uv=vec2(a*1.04,d*.0036-.049*time);
 vec3 t0=noise3(uv);
 vec3 t1=noise3(uv*vec2(3.3,1.8)+.092*t0.rg+vec2(.009*time,-.016*time));
 vec3 t2=noise3(uv*vec2(6.,3.)+.049*t1.gr+vec2(.008*time,.013*time));
 float spikes=pow(max(.0,.37*t0.g+.58*t1.x+.48*t2.r),3.);
 float limb=d-1.03*(t1.x-.5)-.87*(t2.g-.5)-.39*spikes;
 vec3 col=vec3(0.);
 float fire=.29+.68*t0.x+.86*t1.r+.43*t2.g;
 float burst=0.,roots=0.;
 if(wave>=0.&&(panel>0||wave<4.83)&&abs(a)<.92&&d>-82.&&d<34.){
  vec3 surface=vec3(q,sqrt(max(0.,sr*sr-dot(q,q))));
  for(int i=0;i<7;i++){
   vec4 site=activeRegion(i);
   float t=loopAge(site.y);
   float strength=burstAt(t);
   if(strength<.001)continue;
   mat3 axes=loopFrame(i,site.x);
   vec3 centre=axes[1]*sqrt(sq(sr)-sq(site.z));
   if(abs(q.x-centre.x)>4.5*site.z)continue;
   vec3 span=axes[0]*(site.z*loopDirection(i));
   vec3 offset=surface-centre;
   float width=(.9+.36*site.z)*(.71+.54*t1.g);
   float f=bell(length(offset-span)/width);
   float g=bell(length(offset+span)/width);
   roots+=strength*(f*(.45+bell((t-.57)/.32))+g*(.33+bell((t-1.27)/.49)))*(.5+.82*t2.r+.43*t1.b);
   float rim=1.-smoothstep(.0,81.,abs(centre.z));
   burst+=strength*bell(length(q-centre.xy)/(1.48*site.z))*rim*(.49+.51*smoothstep(.48,.7,t));
  }
 }
 if(d>-3.){
  float climb=max(0.,d);
  float halo=.314*exp(-climb*.052)*(.71+fire*.24)+.134*exp(-climb*.023);
  float corona=exp(-climb/(1.59+(3.2+5.1*burst)*sq(t1.r)+(2.06+2.2*burst)*t0.b))*(.12+spikes*.75)*(.46+.83*fire);
  col+=vec3(1.,.36,.052)*halo*(1.+.46*burst)+vec3(1.,.46,.07)*corona*(.83+.47*burst);
 }
 if(d<3.){
  vec3 n=vec3(q/sr,sqrt(max(0.,1.-sq(length(q)/sr))));
  float footprint=log2(820./(size.y*max(.075,n.z)));
  n.yz=turn(.071*gaze.y)*n.yz;
  n.xz=turn(solarPan())*n.xz;
  vec2 g=vec2(atan(n.x,-n.y),asin(clamp(n.z,-1.,1.)));
  // Slow magnetic regions anchor the hotter, faster convection cells.
  vec2 v=g*vec2(1.96,3.54)/PI+vec2(.303,.561);
  vec3 flux=textureLod(flecks,v*2.91+time*vec2(.012,-.013),1.).rgb;
  vec3 flow=textureLod(flecks,v*5.52+.038*flux.rb+time*vec2(-.018,.031),1.).rgb;
  v+=.023*(flux.gr-.5)+.01*(flow.bg-.5);
  vec3 cellsRGB=textureLod(cells,v,footprint-2.4).rgb;
  vec3 fine=textureLod(flecks,v*12.1+.019*flow.rg+time*vec2(.0039,.019),footprint-.38).rgb;
  float grain=textureLod(flecks,v*21.+.011*fine.gr+time*vec2(-.012,.004),footprint+.07).b;
  float activity=.72*dot(cellsRGB,vec3(.35,.50,.15))+.33*flux.r+.42*(flow.r-.5);
  activity+=.52*(fine.g-.5)+.68*(grain-.5);
  vec2 spot=turn(-.73)*(sr*(g-vec2(activeRegion(1).x,.486))+6.8*(flux.gr-.5));
  float pores=bell(length(spot*vec2(.078,.19)))+.62*bell(length((spot-vec2(12.,3.))*vec2(.16,.32)));
  float heat=.123+.84*sq(sat(activity))*(1.-.69*pores);
  vec3 surf=spectrum(heat)+vec3(.108,.037,.006)*flow.r;
  surf+=vec3(1.,.66,.23)*(.51+spikes*.24)*exp(-abs(d)*.147);
  col=mix(surf,col,smoothstep(-1.35,.9,limb));
 }
 if(panel>0)col*=mix(.85,.62,smoothstep(-1.,14.,d));
 col+=vec3(1.,.82,.41)*exp(-abs(limb)*.78)*(.74+spikes*.48);
 if(roots+burst>.001){
  vec3 amber=vec3(1.,.337,.058);
  roots/=1.+.18*roots;
  col+=amber*(.46*burst*exp(-abs(d)*.083)+.54*roots);
  col+=vec3(1.,.74,.36)*sq(burst)*(.15+.22*t1.g)*exp(-abs(d)*.16);
  col+=vec3(1.,.69,.26)*roots*roots*(.41+.53*t2.b);
 }
 return col;
}
void main(){
 vec2 uv=gl_FragCoord.xy/size;
 uv.y=1.-uv.y;
 vec2 p=(uv-horizon())*vec2(widthView(),1.)*sceneHeight();
 vec3 c;
  vec2 h=p+vec2(0.,108.);
  h-=heatHaze(h-starPos);
  c=vec3(.019,.015,.027);
  if(length(h-starPos)>=sr)c+=space(h+vec2(time,0.))*vec3(.81,.54,.41)*.7;
  if(abs(h.x)<425.)c+=prominences(h);
  if(panel>0){
    vec2 q=h-starPos;
    float d=length(q)-sr;
    if(d>1.){
      // Fine, short-lived hot particles drift radially through the corona.
      vec2 wind=vec2(sr*atan(q.x,-q.y),d-time*1.38);
      float flicker=sin01(time*2.1+floor(wind.x/6.)+floor(wind.y/6.)*1.71);
      vec3 sparks=stars(wind*2.,12.,2.6)+stars(wind*4.6,10.,2.);
      c+=sparks*vec3(1.,.607,.27)*flicker*smoothstep(1.,8.,d)*(1.-smoothstep(14.,51.,d));
    }
  }
 float v=length(uv-.5);
 c*=1.-.20*smoothstep(.38,.76,v);
 rendered=vec4(soften(c),1.);
}
`,l=`out vec3 shade;
flat out float kind;
out float flare;
out vec2 glowAxis;
void main(){
 float i=float(gl_VertexID);
 float a=rand(i+8.),b=rand(i*1.7+113.),c=rand(i+113.37),d=rand(i*17.53+2.7),v=rand(i*3.1+9.1);
 float pixel=size.y/sceneHeight();
 vec2 p=vec2(0.);
 float radius=1.;
 kind=0.; flare=0.;glowAxis=vec2(1.,0.); shade=vec3(0.);

   // Stagger adjacent strands so the leading jet clears the lower loops.
   const float samples=144.;
   float line=floor(i/samples);
   int zone=max(0,int(line/36.)-1);
   vec4 site=activeRegion(zone);
   float u=(mod(i,samples)+.08+.84*rand(line+1.2))/samples;
   float bundle=floor(line/6.);
   float seed=rand(bundle+32.1);
   float strand=rand(line+3.7);
   float t=loopAge(site.y)-.166*seed-.039*strand;
   float power=burstAt(t);
   bool jet=mod(line,6.)<2.;
   if(power<.001||(jet&&(t<.53||t>1.5))){gl_Position=vec4(2.,2.,0.,1.);gl_PointSize=1.;return;}
   float phase=TAU*rand(bundle+8.);
   float spread=.71+.31*seed+.062*strand;
   float along=u-t*(.45+.20*seed);
   vec3 flow=noise3(vec2(along*.45,bundle*.216+.012*strand));
   float x,h,z,emission;
   float fall=smoothstep(1.24,4.41,t);
   if(jet){
     float age=t-.625-.37*u-.071*rand(bundle+1.);
     h=site.w*(.97+.43*seed)*u;
     x=site.z*(.79+.16*strand)+h*(-.28+.12*sin(phase)-.45*u);
     emission=bell(age/.17)*smoothstep(.54,.76,t);
     emission*=1.16*(1.-u)*(.52+.6*strand);
   }else{
     // Tighten the low loops, then release and drain along the field.
     float arc=sin(PI*u);
     float preload=.067+.312*smoothstep(.0,.36,t)-.25*smoothstep(.4,.64,t);
     float onset=t-.22*u;
     float lift=preload+.89*smoothstep(.61,.97,onset)+.052*bell((onset-1.04)/.23)-.86*fall;
     float twist=phase+7.6*u-1.39*t+.59*strand;
     h=site.w*lift*arc*(spread+.086*sin(twist)+.11*cos(PI*u));
     x=site.z*(spread*cos(PI*u)+.074*sin(phase+u))+h*(.11*cos(twist)-.31+.16*sin(phase));
     float age=t-.68-(.91+.29*seed)*u;
     emission=(.38+.91*bell((age-.11)/.33))*(1.-smoothstep(1.16,2.86,age));
     emission*=smoothstep(-.57,.08,age)*(1.-.2*arc);
     emission+=.87*bell((t-.443)/.184)+.53*bell((age-1.12)/.42)*smoothstep(.5,.93,u);
   }
   x=(x+1.85*(flow.g-.5)+1.12*(strand-.5))*loopDirection(zone);
   h+=1.96*(flow.r-.5)+.48*(a-.5);
   z=site.z*((seed-.5)*.52+.097*cos(phase+5.*u)+.093*(strand-.5));
   vec3 world=loopFrame(zone,site.x)*vec3(x,sqrt(max(0.,sq(sr+h)-x*x-z*z)),z);
   p=starPos+world.xy+heatHaze(world.xy);
   float limb=length(world.xy)-sr;
   float visible=(world.z<0.?smoothstep(-.8,.1,limb):1.)*smoothstep(.0,.6,h);
   float flux=(.14+3.02*sq(flow.b))*(.18+1.44*sq(sin01(19.*along+phase+strand)))*(.25+1.46*flow.r);
   float gain=visible*power*emission*flux*(.67+.63*strand);
   gain*=zone==0?1.02:.036*site.w;
   if(panel>0)gain*=zone==0?3.12:2.35;
   kind=-1.;
   // Only cooler material well in front of the bright limb absorbs its light.
   float disk=1.-smoothstep(-11.,-1.,limb);
   float cool=smoothstep(.1,.91,seed)*smoothstep(2.6,9.3,h);
   radius=.99+.58*strand;
   float heat=.48*flow.g+.17*strand+.27*power-.39*fall;
   shade=mix(vec3(1.,.21,.023),vec3(1.,.72,.24),sq(sat(heat)))*gain*.119;
   flare=disk*gain*(.012+.12*cool);
   shade*=1.-disk*(.08+.63*cool);
   shade+=vec3(.48,.061,.009)*flare;
   if(mod(line,5.)<.5){
     radius=3.6+3.52*strand;
     shade=vec3(1.,.27,.045)*gain*.017;
     flare*=.041;
   }
   if(daylight){
     flare=.79*shade.r;
     shade=vec3(.914,.36,.064)*flare;
   }
 vec2 uv=sceneUV(p-vec2(0.,108.));
 gl_Position=vec4((uv*2.-1.)*vec2(1.,-1.),.0,1.);
 gl_PointSize=clamp(pixel*radius,1.,158.);
}
`,i="/assets/cells-DR-5tv92.webp",d={maps:{flecks:t,dust:s,cells:i},shared:e+o,surface:a,points:{vertex:l,fragment:n,count:288*144}};export{d as default};
