out vec4 rendered;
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
