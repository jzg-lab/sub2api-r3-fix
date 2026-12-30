out vec3 shade;
flat out float kind;
out float flare;
out vec2 glowAxis;
void main(){
 float i=float(gl_VertexID);
 float a=rand(i+8.);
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
   if(visible==0.||emission==0.){gl_Position=vec4(2.,2.,0.,1.);gl_PointSize=1.;return;}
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
