out vec4 rendered;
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
