out vec3 shade;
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
