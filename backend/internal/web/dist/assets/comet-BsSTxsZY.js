import{s as e,a as t}from"./system-kupBWGqB.js";import{r as n}from"./rings-IUN1R3K0.js";import{d as o}from"./diffraction-Bizm851c.js";import{f as a}from"./filaments-3uzS250y.js";import{s}from"./stellar-CeZgB6ow.js";const c=`vec3 comet(vec2 q, vec3 bg){
 float x=q.x,y=q.y,r=length(q),u=max(0.,x);
 float age=t*1.42+impulse()*.51;
 float width=(6.+.048*u)*(1.+impulse()*.72);
 vec2 axes=tails(u);
 float ion=y-axes.x,tail=y-axes.y;
 float f=smoothstep(-18.,10.,x)*exp(-u*.0024);
 vec3 gas=tex(vec2((u-age*205.)*.0011,ion*.0052+age*.014));
 vec3 dust=tex(vec2((u-age*91.)*.0016,tail*.0046+age*.022));
 float fine=(noise(vec2(u*.0015-age*.17,tail/(width*3.)+.22*dust.x+age*.04)));
 float beam=bell(ion/(width*.18+.22))*(1.95+gas.g)+bell(ion/width)*(.63+1.35*gas.x);
 float body=bell(tail/(width*2.35))*(.38+.83*dust.r+fine*fine);
 vec3 c=bg+f*(vec3(.21,.64,1.09)*beam+vec3(.72,.56,.42)*body);
 for(int i=0;i<8;i++){
  float k=float(i);
  float s=sin(.012*u-1.23*age+k*1.73);
  float strand=tail-width*(.52*k-1.83+s*.28+.29*sin(u*.023-.95*age+k)+.25*(dust.y-.5));
  c+=vec3(.87,.79,.65)*f*bell(strand/(.85+.006*u))*(.31+.28*s);
 }
 c+=vec3(.23,.92,1.)*(.65*bell(r/24.)+.22*bell(r/46.))*(1.+.16*sin(3.*age));
 c+=vec3(.8,1.,1.)*(2.3*bell(r/6.5)+.28*exp(-abs(y+.42*x)*.63-r*.008));
 return c;
}
// A distant inclined disc at rest. Sample the old population, young knots
// and dust in depth order. The bulge extends above and below the disc.
vec3 telescope(vec2 pos){
 vec2 p=rot(.457)*pos;
 if(abs(p.x)>1.43||abs(p.y)>.81)return vec3(0.);
 // Tidal extensions warp away from the bright inner disc.
 p.y+=p.x*p.x*(.034-.082*p.x);
 float d=length(p*vec2(1.,1.98));
 float bulge=.95*exp(-d*15.7)+.18*exp(-d*5.8);
 vec3 halo=vec3(1.,.874,.718)*bulge;
 vec3 c=halo*(.54+.29*tanh(p.y*24.));
 vec3 core=vec3(1.,.956,.89);
 vec2 uv=vec2(p.x*(.88-.127*p.x),p.y/.274);
 vec3 wisps=textureLod(noiseMap,uv*vec2(.48,.26)+.371,2.65).rgb;
 float outer=smoothstep(.14,1.,length(uv));
 uv+=outer*(vec2(.23,.21)*(wisps.rg-.5)+vec2(.054*sin(7.*p.x),.072*cos(9.*p.x)));
 float r=length(uv);
 float edge=1.-smoothstep(.49,1.,r+.34*outer*(wisps.b-.47));
 if(edge>.0){
   mat2 view=rot(1.12);
   vec2 geo=view*uv;
   vec3 midplane=textureLod(moonMap,.5+.5*geo,.61).rgb;
   vec3 bottom=textureLod(moonMap,.5+.5*(geo-view*vec2(0.,.072)),1.24).rgb;
   vec3 cover=textureLod(moonMap,.5+.5*(geo+view*vec2(0.,.047)),.95).rgb;
   vec3 floc=tex(geo*.756);
   float older=pow(.47*midplane.r+.34*bottom.r+.19*cover.r,1.57);
   float gas=(.43*midplane.b+.31*bottom.b+.26*cover.b)*(.84+.44*wisps.b);
   float tau=pow(midplane.g*.73+cover.g*.27,2.2);
   float textureDust=clamp(.18+1.42*floc.r+.52*wisps.g,.37,1.78);
   vec3 transmit=exp(-vec3(2.1,2.76,3.64)*tau*textureDust*smoothstep(.034,.24,r));
   vec3 disc=vec3(.498,.464,.442)*older+vec3(.266,.401,.615)*gas*gas;
   vec3 light=(disc+c)*transmit;
   light+=vec3(.29,.41,.65)*sq(cover.b)*.31+vec3(.22,.236,.29)*older*.39;
   // The same point spread function applies to the unresolved knots and the field.
   float stars=rand(floor((pos+2.)*268.));
   float grain=rand(floor((pos+4.)*437.))-.5;
   light*=1.+(.31*grain+.13*(stars-.5))*smoothstep(.013,.12,d);
   light+=vec3(.71,.836,1.)*pow(stars,58.)*(.37*gas+.038)*transmit;
   c=mix(c,light,edge);
 }
 float plume=bell((p.y+.049*sin(5.*p.x)+.074*(wisps.b-.5))/.085);
 c+=vec3(.084,.154,.241)*plume*outer*sq(wisps.r)*(1.-smoothstep(.63,1.32,abs(p.x)));
 c+=halo*(.46-.29*tanh(p.y*24.));
 c+=core*(.59*exp(-81.*d)+.33*exp(-176.*d));
 return c*(1.-smoothstep(1.03,1.4,d));
}
vec3 islands(vec3 bg,vec2 pixel){
 float aspect=res.x/res.y;
 vec2 p=(pixel/res)-orbit*vec2(.008,.011);
 float portrait=1.-smoothstep(.59,1.31,aspect);
 vec2 home=mix(vec2(.235,.341),vec2(.282,.253),portrait);
 vec2 pos=(p-home)*vec2(aspect,1.)/mix(.404,.201,portrait);
 vec3 galaxy=telescope(pos);
 // Small dwarf companions at the same distance, with their own half-light radii.
 vec2 companion=rot(-.61)*(pos-vec2(.408,.121));
 float dc=length(companion*vec2(1.,1.61));
 vec2 dwarf=rot(-.79)*(pos+vec2(.53,.01));
 float ds=length(dwarf*vec2(1.,1.14));
 galaxy+=vec3(.982,.887,.76)*(.51*exp(-dc*53.)+.116*exp(-dc*18.)+.76*exp(-ds*78.));
 vec2 back=rot(.31)*((p-vec2(.810,.708))*vec2(aspect,1.));
 back/=mix(1.,.55,portrait);
 float r=length(back*vec2(1.85,9.1));
 vec3 remote=vec3(.91,.89,1.)*exp(-r*13.)*(.49+bell(back.y*352.)*.72)*(1.-.67*bell((back.y-.001)*1538.))+vec3(.94,.8,.5)*exp(-length(back)*93.);
 return bg*.86+galaxy*.819+remote*vec3(.485,.456,.417);
}

vec3 renderBody(vec2 q,vec2 pos,vec2 pixel,vec3 bg){
 return comet(q,islands(bg,pixel));
}
`,d={maps:{noiseMap:a,moonMap:s},shared:e,surface:t+c,points:{vertex:n,fragment:o,count:1950}};export{d as default};
