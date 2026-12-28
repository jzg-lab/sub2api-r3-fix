import{d as e}from"./deep-Cw8HApFQ.js";import{r as n,p as t}from"./rayTable-C4tYIvmg.js";import{p as o}from"./probe-B6mH01Oy.js";import{d as r}from"./diffraction-Bizm851c.js";import{f as a}from"./filaments-3uzS250y.js";const s=`// Distances are in disk radii. Use r^(3/2) for the inward drift so the
// angular velocity omega / r^(3/2) has a continuous, analytic integral.
const float observerR=3.62;
const float edgeR=2.08;
const float omega=.28;
const float cameraRate=.116;
const float drift=.022;
const int layers=8;
const float streamSpacing=.408;
const float streamCount=17.;
// Project the dust and the lensed corona in the same unrolled camera.
// Only the angular parallax of nearby grains has a delayed component.
float focal(){return max(1.27,lensSize()*1.76);}
float eyeLift(){return (.207+.022*gaze.y+.013*(gaze.y-pivot.y))/focal();}
float panLag(){return .074*(gaze.x-pivot.x)+.018*gaze.x;}
// Grazing view just above the disk. Keep the same pitch for the
// projected grains and the inverse rays through the eight dust streams.
vec2 camera(){
 return normalize(vec2(1.,eyeLift()/1.63));
}
vec2 diskProject(vec3 world){
 vec2 cs=camera();
 vec2 v=vec2(observerR-world.z,eyeLift()-world.y);
 vec2 p=focal()*vec2(world.x,dot(v,vec2(-cs.y,cs.x)))/max(.05,dot(v,cs));
 p.y+=discTilt()*(p.x+axis().x-.5*widthView());
 return (axis()+p)/vec2(widthView(),1.);
}
vec2 diskRay(vec2 screen){
 vec2 cs=camera();
 vec2 ray=screen-axis();
 ray.y-=discTilt()*(screen.x-.5*widthView());
 float f=focal();
 return vec2(ray.x,ray.y*cs.x+f*cs.y)/(f*cs.x-ray.y*cs.y);
}
// Solve the apparent contact of the luminous ring with the top of the
// innermost dust. Both the rim glow and the grazing illumination start here.
vec2 contact(float radius,float side){
 vec2 cs=camera();
 vec2 point=vec2(side*radius,0.);
 for(int pass=0;pass<2;pass++){
   float x=point.x/max(.1,focal());
   float q=1.+x*x;
   float k=observerR/q;
   float z=k-sqrt(max(.0,(edgeR*edgeR-observerR*(observerR-k))/q));
   vec2 segment=vec2(z,eyeLift()-.067/focal());
   float y=focal()*dot(segment,vec2(-cs.y,cs.x))/dot(segment,cs);
   float roll=discTilt()*(point.x+axis().x-.5*widthView());
   point=vec2(side*sqrt(max(.01,radius*radius-sq(y+roll-ringLift))),y+roll);
 }
 return point;
}
float circleOfConfusion(float z){
 // Focus on the far side of the foreground, preserving the fine inner rim.
 return .020*max(0.,abs(1./z-1./1.305)-.093);
}
float inflow(float r){
 return 1.-smoothstep(edgeR,3.54,r);
}
float arrival(float r){
 if(wave<=0.||wave>=2.5)return 0.;
 float t=wave-recoilDelay-.392*(r-edgeR);
 return ignition()*.58+.78*bell((t-.265)/.70)*smoothstep(.0,.285,t)*(1.-smoothstep(1.24,1.75,t));
}
float discRadius(float clockR){return pow(max(.1,clockR),.66666667);}

float streamStep(float clock){return .62+clock*drift/streamSpacing;}
float streamRadius(float layer){return 3.0+layer*streamSpacing;}
float streamID(float index){return mod(index,streamCount);}
float streamFade(float layer){
 float outer=float(layers);
 return smoothstep(.0,.63,layer)*(1.-smoothstep(outer-.57,outer,layer));
}
// The tracking camera overtakes the disk. The faster inner orbits
// nearly match it, so the nearer outer dust crosses the frame faster.
float apparentRate(float k){return cameraRate-omega/k;}
float streamPhase(float k,float id){
 float start=streamRadius(float(layers));
 return (cameraRate*(start-k)-omega*log(start/k))/drift-.431*id+panLag();
}
float streamPitch(float id){return 2.05+.57*rand(id+4.);}

// A dust clump keeps its own coordinates over the whole orbit. There is no
// animation of the surface in this frame. Only its orbit and the light move.
float streamLift(float u,float id){
 float crest=sin01(7.03*u+2.13*id);
 return .096*sin(5.5*u+id)+.072*cos(11.54*u+4.*id)+.047*sin(24.7*u-1.2*id)
       +.281*sq(sq(crest))*(.48+.52*rand(id+9.2));
}
vec2 streamShape(float id){
 return vec2(.025+.044*rand(id+14.),.199+.055*rand(id+21.))/focal();
}

// Near intersection of a sightline with a cylindrical orbit. 'closest'
// is the forward depth of the point nearest the rotation axis.
float orbitDepth(float r,float closest,float nearSq,float slopeSq){
 return closest-sqrt(max(0.,(r*r-nearSq)/slopeSq));
}
// RGB is integrated light from three directions and alpha is coverage.
// The clamped vertical sample keeps the dense back of the ridge opaque.
uniform sampler2D streams;
vec2 dustUV(float theta,float layer,float id,float h){
 float u=(theta-streamPhase(streamRadius(layer),id))*streamPitch(id);
 vec2 shape=streamShape(id);
 float v=.5+(shape.x-h)/shape.y+streamLift(u,id);
 return vec2(u+.03*(v-.5),v);
}
// Diffuse crests transmit light from the adjacent orbit. Deeper dust is opaque.
float dustOpacity(float layer,float v,float coverage){
 return streamFade(layer)*coverage*(.58+.39*smoothstep(.28,.62,v));
}
float transmission(float layer,float id,float theta,float h){
 if(layer<=0.)return 1.;
 vec2 p=dustUV(theta,layer,id,h);
 float block=textureLod(streams,vec2(p.x,clamp(p.y,.025,.8)),2.1).a;
 return 1.-dustOpacity(layer,p.y,block);
}

float incidentLight(float layer,float id,float theta,float h){
 // Test the next inner ring along the grazing ray from the bright limb.
 float angle=theta-.096-.035*sin(2.4*theta);
 return transmission(layer-1.,streamID(id-1.),angle,h-.004);
}
float hotspot(float theta){
 return .55+.65*sq(.5+.5*cos(6.8*theta+1.46));
}

// The most defocused dust passes between the camera and every light source.
float nearTransmission(vec2 ray,out float scatter) {
 const float r=3.068;
 float k=r*sqrt(r);
 float q=1.+sq(ray.x);
 float closest=observerR/q;
 float z=orbitDepth(r,closest,observerR*(observerR-closest),q);
 scatter=0.;
 float height=(eyeLift()-ray.y*z)*focal();
 if(height>.405)return 1.;
 float theta=atan(ray.x*z,observerR-z);
 float a=theta-time*apparentRate(k)-panLag();
 // The fast, out-of-focus dust shears into long wakes. Seed each one in
 // orbit space so a pass keeps its profile as the camera moves through it.
 float track=.18-.89*a;
 float id=floor(track);
 float mass=rand(id+1.7);
 float offset=fract(track)-(.32+.36*rand(id+6.2));
 float extent=.152+.115*rand(id+4.09)+.046*sign(offset);
 float crest=1.-smoothstep(.012,extent,abs(offset));
 if(crest<=0.)return 1.;
 float strand=a*(.87+.46*rand(id+17.78))+rand(id+6.19);
 vec2 wind=vec2(strand+.18*height,1.36*height);
 vec3 knots=textureLod(flecks,wind,2.12).rgb;
 knots+=.52*(textureLod(flecks,wind*vec2(5.6,2.43),2.05).gbr-.49);
 float hill=.055+(.046+.065*mass)*crest+.011*sin(27.*a+1.)+.133*(knots.r-.48)-.029*lowWindow();
 float v=.50+(hill-height)/.285;
 if(v<=0.)return 1.;
 float u=strand*2.15+.21+.049*(knots.g-.46)-.195*height;
 vec4 veil=textureLod(streams,vec2(u,clamp(v,.04,.79)),2.56);
 vec4 eddy=textureLod(streams,vec2(u*1.175+.19+.63*theta,clamp(v+.17*(knots.b-.53)-.025,.07,.81)),3.22);
 float opacity=mix(veil.a+.54*eddy.a*(1.-veil.a),smoothstep(.09,.69,v),.32);
 scatter=(.394*veil.r+.203*eddy.r)*smoothstep(.12,.42,v)*(.28+1.40*knots.g);
 scatter+=.119*knots.b+.055*knots.r;
 return 1.-(.45+.49*mass)*opacity*crest*smoothstep(.0,.13,v);
}
`,i=`out vec4 rendered;

// Blend two time windows so shear does not wind the dust into solid rings.
float stream(float angle,float d,float age){
 float speed=.067/pow(1.+max(0.,d),1.5);
 float a=angle-.030*time-speed*age;
 vec2 uv=vec2(2.*a+.16*d,.42*log(1.+max(0.,d)));
 vec3 eddy=texture(flecks,uv*vec2(.5,1.73),-1.5).rgb;
 uv.y+=.021*(eddy.g-.48);
 vec3 fiber=texture(flecks,uv*vec2(1.,3.1),-1.85).rgb;
 float rope=texture(flecks,uv*vec2(2.,6.4)+fiber.rg*.009,-2.).r;
 return pow(sat(.77*eddy.r+.65*fiber.g+.45*rope-.17),3.);
}

void main(){
 vec2 uv=gl_FragCoord.xy/size;
 uv.y=1.-uv.y;
 const float radius=.084;
 vec2 p=turn(.72)*((uv-vec2(focus,viewY))*vec2(widthView(),1.)-.004*pivot)/radius;
 float r=length(p);
 vec2 dir=p/max(.001,r);
 float cut=r-1.;
 vec3 pearl=vec3(1.,.905,.794),gold=vec3(1.,.613,.303);
 // The far side folds over the shadow. The near side crosses in front.
 const float pitch=.205;
 vec2 plane=dir/vec2(1.,pitch);
 float sine=inversesqrt(max(.0001,dot(plane,plane)));
 float cosine=plane.y*sine*sqrt(1.-pitch*pitch);
 // Beloborodov approximation, in units of the shadow radius (3 sqrt(3) M).
 float bend=.19245*sq(1.-cosine);
 float d=r*r/max(.0001,sqrt(sq(r*sine)+bend*bend)+bend)-.873;
 float a=atan(plane.y,-plane.x)/TAU;
 float t=fract(time/5.),v=fract(t+.5);
 float dust=mix(stream(a,d,5.*(t-.5)),stream(a,d,5.*(v-.5)),sq(cos(PI*t)));
 float doppler=.53+.61*sat(-dir.x);
 float density=smoothstep(-.18,.09,d)*exp(-max(0.,d)*.86);
 float hot=doppler*density*(.185+1.46*dust+.24*bell((d-.18)/.139));
 vec3 color=mix(gold,pearl,sat(hot)) * hot;
 // Narrow lensed light and sparse background stars share the same shadow.
 float cover=smoothstep(-.17,.07,d)*(1.-smoothstep(.28,3.22,d))*smoothstep(-.34,.01,p.y);
 float width=.84/(size.y*radius);
 vec3 arc=pearl*(1.6*bell(cut/width)+.45*bell(cut/.038)+.25*bell(cut/.11));
 float glow=(1.-cover)*(1.-.71*smoothstep(-.12,.78,dir.y));
 arc+=gold*(.211*bell((cut-.07)/.31)+.36*bell((cut-.079)/.063)*dust);
 color+=arc*glow*doppler;
 vec2 lens=p*(1.-1./max(.01,r*r))*106.+vec2(.77*time,0.);
 vec3 stars=caustics(lens+832.,40.)*2.05+caustics(lens+35.,21.)*.82;
 color+=smoothstep(.13,.48,cut)*stars*(1.-cover)*.71;
 color*=1.-smoothstep(.23,.49,abs(uv.y-.5));
 rendered=vec4(eclipse(color,r,.95*(1.-cover)),1.);
}
`,l=`out vec4 rendered;

vec3 pinpoints(vec2 p) {
 vec2 cell=floor(p);
 float flux=rand2(cell);
 vec2 q=fract(p)-.16-.68*vec2(rand(flux*193.),rand(flux*233.));
 float r2=dot(q,q);
 return vec3(1.,.86,.71)*pow(flux,13.)*(.85*exp(-r2*1200.)+.06*exp(-r2*70.));
}

// The close camera is in a local stationary frame at 10.5 M. Each lookup
// returns the radius in M at the first or second crossing of the disk.
const float observerU=1./10.5;
float rayRadius(float x, float phi) {
 vec2 b=textureLod(paths,vec2(x,phi/TAU+.5/float(textureSize(paths,0).y)),0.).rg;
 return 514./max(.001,dot(b,vec2(256.,1.)));
}
vec3 diskImage(float r,float lambda,float azimuth,float blur) {
 if(r<5.7||r>46.)return vec3(0.);
 // Circular geodesic emitter. Lambda is the signed axial angular momentum
 // per unit photon energy. Shift includes orbital and gravitational terms.
 float rate=1./(r*sqrt(r));
 float g=sqrt((1.-3./r)/(1.-2.*observerU))/(1.-lambda*rate);
 float colorShift=sat((g-.5)*.84);
 vec3 tint=mix(vec3(1.,.625,.437),vec3(1.,.947,.865),colorShift);
 float phi=azimuth-time*(cameraRate-omega*pow(6./edgeR,1.5)*rate);
 vec2 p=vec2(phi/TAU,log(r)*.74);
 vec3 patches=textureLod(flecks,p+vec2(.17,.33),blur).rgb;
 float heat=dot(patches,vec3(.39,.21,.17))+.58;
 float radial=smoothstep(5.7,6.65,r)*exp(-.086*(r-6.))*(1.-smoothstep(27.,46.,r));
 // The bolometric redshift factor is g^4 before exposure compression.
 float powerAtEye=radial*sq(g*g);
 return tint*heat*powerAtEye/(1.+.82*powerAtEye);
}

vec3 corona(vec2 p,float radius,float pulse) {
 float r=length(p);
 float d=r-radius;
 vec3 c=vec3(.006,.006,.008);
 if(d<-.88)return c;
 vec2 dir=p/max(.0001,r);
 float toward=sat(.5-.5*dir.x);
 float delta=abs(d);
 vec3 ivory=vec3(1.,.805,.698);
 float intensity=(.81+.38*toward)*(1.+.56*pulse);
 // Short and long wings of the optical glare around the critical curve.
 float falloff=delta*(1.46-.79*toward)/max(.82,radius);
 c+=vec3(.469,.388,.352)*exp(-falloff*6.32)*intensity*smoothstep(-.88,-.36,d);
 c+=ivory*intensity*(.134*exp(-falloff*22.)+.419*exp(-falloff*92.));
 float width=.0031+.57/size.y;
 c+=vec3(1.13,1.02,.93)*bell((d-.003)/width)*intensity*.76;
 if(d<=0.)return c;

 // Map the angular distance from the optical axis to the impact
 // parameter b/b_crit, b_crit = sqrt(27) M for a non-rotating hole.
 float critical=sqrt(27.*(1.-2.*observerU))*observerU;
 float q=r/radius;
 float impact=q*inversesqrt(1.+sq(critical)*(q*q-1.));
 float x=sqrt(max(.0,impact-1.));
 float slope=eyeLift()/observerR;
 float phi=atan(slope,dir.y);
 float lambda=-sqrt(27.)*impact*dir.x*inversesqrt(1.+slope*slope);
 float az=atan(dir.x*sin(phi),cos(phi)*sqrt(1.+slope*slope));
 float first=rayRadius(x,phi);
 float second=rayRadius(x,phi+PI);
 vec3 images=diskImage(first,lambda,az,2.4)+.295*diskImage(second,lambda,az+PI,3.8);
 c+=intensity*images*.69;
 float distance=smoothstep(0.,.21,d);
 float sector=atan(p.y,p.x)/TAU;
 vec2 wind=vec2(sector+.012*time,1.89*d);
 float grain=textureLod(flecks,wind,1.5).r;
 grain+=.42*(textureLod(flecks,wind*vec2(2.,2.07),.82).g-.46);
 c+=ivory*(.207+.364*toward)*distance*(.418+1.21*grain);
 c+=ivory*.253*bell((d-.11)/.122)*smoothstep(0.,.058,d);
 vec2 lens=dir*(.82+impact-1.)*radius;
 c+=smoothstep(.012,.075,d)*(pinpoints(lens*13.)*.76+pinpoints(lens*24.)*.84);
 if(panel>0){
  vec2 rays=lens*166.+vec2(2.52*time,0.);
  vec2 material=vec2(sector*2.+.014*time,d*1.763);
  float grit=noise1(material)+.34*noise1(material*5.);
  float veil=pow(sat(grit),4.)*(.71+.59*toward);
  c*=.095+.79*exp(-5.28*d);
  c+=ivory*.83*veil*exp(-2.8*d)+.39*pinpoints(lens*57.);
  c+=caustics(rays,26.)*1.48+caustics(rays+13.,42.)*2.17;
 }
 return c;
}

// The nearest folds mask both the probe and the light behind them. Stop
// tracing once no appreciable light can reach the eye.
vec3 accretion(vec3 background, vec2 ray, float clock, vec2 sun, float emission, inout float visibility) {
 float slopeSq=1.+sq(ray.x);
 float closest=observerR/slopeSq;
 float nearSq=observerR*(observerR-closest);
 float stepR=streamStep(clock);
 vec3 ivory=vec3(1.,.89,.806);
 float flare=emission*(1.+.94*ignition());
 vec3 col=background+ivory*flare*(.59*exp(-length(sun)*11.)+.15*exp(-length(sun)*3.9));
 if(ray.y<-.048/focal())return col;
 float edgeZ=orbitDepth(edgeR,closest,nearSq,slopeSq);
 float lip=(ray.y-eyeLift()/edgeZ)*focal();
 vec2 pos=vec2(ray.x*edgeZ,observerR-edgeZ);
 float phi=atan(pos.x,pos.y);
 float heat=noise1(vec2(1.9*(phi-apparentRate(3.)*clock),lip*6.));
 float back=exp(-abs(lip)*23.);
 vec3 edge=vec3(.049,.036,.034)+ivory*(.16+.22*heat)*back;
 col=mix(col,edge,smoothstep(-.008,.01,lip+.007*(heat-.5)));
 col+=ivory*.074*exp(-abs(lip)*93.);
 float glancing=emission*exp(-length(sun)*2.74);
 // Warm light backscatters off the fine material immediately above the
 // dense flow. The dark interior is clear above this tangential path.
 float delta=lip+.059+.027*(heat-.5);
 float mist=(.063*bell(delta/.056)+.053*bell(delta/.023))*smoothstep(.0,.086,ray.y*focal());
 float bright=.84*glancing+.18+heat*.24;
 col+=ivory*bright*mist*(1.+ignition()*.85);
 float fromLeft=sat(.5-ray.x*.87);
 float texels=float(textureSize(streams,0).x)/focal();
 vec3 radiance=vec3(0.);
 float through=1.;
 for(int i=layers-1;i>=0;i--) {
   float layer=float(i)+1.-fract(stepR);
   float id=streamID(float(i)+floor(stepR));
   float ring=discRadius(streamRadius(layer));
   if(ring*ring<nearSq)continue;
   float z=orbitDepth(ring,closest,nearSq,slopeSq);
   float h=eyeLift()-ray.y*z;
   vec2 shape=streamShape(id);
   if(h>shape.x+1.03*shape.y)continue;
   float theta=atan(ray.x*z,observerR-z);
   vec2 coord=dustUV(theta,layer,id,h);
   if(coord.y<.034)continue;
   float blur=circleOfConfusion(z);
   float scale=texels*z*streamPitch(id)/ring;
   // Integrate the footprint of an 11 ms exposure into the focus blur.
   float shutter=(panel>0?.004:.011)*apparentRate(streamRadius(layer))*ring*focal()/z;
   if(panel>0)blur*=.44;
   float lod=clamp(.5*log2(sq(scale)*(sq(.94/size.y)+sq(blur)+sq(.34*shutter))),0.,5.);
   vec2 uv=vec2(coord.x,clamp(coord.y,.025,.807));
   vec4 knot=textureLod(streams,uv,lod);
   float opacity=dustOpacity(layer,coord.y,knot.a)*smoothstep(.0,.08,ring*ring-nearSq);
   if(opacity<.002)continue;

   visibility*=1.-opacity*(1.-smoothstep(.83,1.08,z));
   float depthLight=smoothstep(.52,1.28,z);
   float inc=incidentLight(layer,id,theta,h);
   float side=hotspot(theta);
   float key=mix(knot.r,knot.b,.31*(1.-fromLeft))*side;
   float keyLight=(.08+.92*inc)*key;
   float fill=knot.g*(.139+.122*depthLight);
   vec3 grains=textureLod(flecks,coord*vec2(3.23,1.26)+vec2(.31*id,id),lod+.28).rgb;
   float fleck=.22+1.06*grains.r+.46*grains.g;
   float base=.005+.042*grains.b+.089*(1.-depthLight);
   float pulse=arrival(ring);
   float distanceLight=.348+.376*depthLight+.112*fromLeft+.75*glancing;
   float light=(1.22*keyLight+fill)*distanceLight*fleck;
   vec3 tint=mix(vec3(1.,.847,.749),ivory,depthLight);
   if(panel>0)light*=.58+1.38*fleck*fleck;
   vec3 scatter=tint*light*(1.+.86*pulse)+vec3(.961,.902,.86)*base;
   // Occlusion is accumulated before lens glare, including at both feet
   // of the luminous arc. The same near-side material receives its light.
   float edgeGlow=exp(-abs(ring-2.22)*4.72)*(.152+.65*glancing);
   float rimLight=sat(1.08-opacity)*.396+.12*key;
   scatter+=ivory*glancing*(.08+.27*inc)*(1.-smoothstep(1.1,1.67,z));
   scatter+=ivory*edgeGlow*(.049+rimLight)*(.65+fleck*.46)*(1.+.98*ignition());
   radiance+=through*scatter*opacity;
   through*=1.-opacity;
   if(through<.009)break;
 }
 return radiance+through*col;
}
void main(){
 vec2 uv=gl_FragCoord.xy/size;
 uv.y=1.-uv.y;
 float aspect=widthView();
 float pulse=ignition();
 float radius=lensSize();
 vec2 screen=uv*vec2(aspect,1.);
 vec2 center=focusCenter();
 if(travel<1.)screen=center+(screen-flightCenter())*(radius/flightRadius());
 vec3 col=corona(screen-center,radius,pulse);
 vec2 foot=contact(radius,-1.);
 vec2 point=screen-axis();
 vec2 sun=point-foot;
 vec2 other=point-contact(radius,1.);
 // Expose for the bright approaching limb when it fills the portrait crop.
 float emission=.88-.24*lowWindow();
 float visibility=1.;
 vec2 ray=diskRay(screen);
 col=accretion(col,ray,time,sun,emission,visibility);
 vec3 probe=panel>0?col:surveyor(col,screen/vec2(aspect,1.),size,pivot,time,vec2(.404,.537),.546,.72,vec3(1.,.826,.66));
 // Let the material occlude the probe and particles before lens glare.
 float scatter;
 float through=nearTransmission(ray,scatter);
 if(panel>0)through=mix(.64,1.,through);
 float grazing=exp(-length(sun)*2.38);
 float veilLight=(.451*grazing+scatter*(.688+1.18*grazing))*(1.-.42*lowWindow());
 vec3 foreground=vec3(.064,.061,.059)+vec3(1.,.907,.836)*veilLight*(1.+.42*pulse);
 col=mix(foreground,mix(col,probe,visibility),through);
 float glow=.613*exp(-length(sun)*5.59)+.127*exp(-length(other)*11.9);
 float streak=(.18*exp(-abs(sun.x)*3.81)+.134*exp(-abs(sun.x)*.29))*bell(sun.y/.012);
 streak+=.079*exp(-abs(other.y)*117.-abs(other.x)*5.4);
 col+=vec3(1.,.861,.76)*(glow+streak)*emission*(1.+pulse)*(.73+.27*through*visibility);
 col*=1.-.20*smoothstep(.35,.82,length(uv-.5));
 col/=1.+lowWindow()*(.10+.21*pulse)*smoothstep(.29,.95,col.r);
 rendered=vec4(eclipse(col,length(screen-center)/radius,through*visibility),1.);
}
`,c=`out vec3 shade;
flat out float kind;
out float flare;
out vec2 glowAxis;

// Follow a grain's sightline through the next two, closer folds.
float grainVisibility(vec2 ray,float layer,float id) {
 float slopeSq=1.+sq(ray.x);
 float closest=observerR/slopeSq;
 float nearSq=observerR*(observerR-closest);
 float scatter;
 float visible=nearTransmission(ray,scatter);
 for(int i=1;i<=2;i++) {
   layer+=1.;
   if(layer>=float(layers))break;
   id=streamID(id+1.);
   float ring=discRadius(streamRadius(layer));
   float z=orbitDepth(ring,closest,nearSq,slopeSq);
   float theta=atan(ray.x*z,observerR-z);
   visible*=transmission(layer,id,theta,eyeLift()-ray.y*z);
 }
 return visible;
}

void main(){
 float i=float(gl_VertexID);
 float clock=time;
 float index=mod(i,float(layers));
 float layer=index+1.-fract(streamStep(clock));
 float id=streamID(index+floor(streamStep(clock)));
 // Seed grains by persistent stream identity, not draw order. Recycling
 // one stream at the horizon must not shuffle the other seven.
 float seed=floor(i/float(layers))+2191.*id;
 float a=rand(seed+9.),b=rand(seed+323.),c=rand(seed*3.4+19.),d=rand(seed*1.42+33.);
 float k=streamRadius(layer);
 float ring=discRadius(k);
 float phase=streamPhase(k,id);
 float theta=mod(1.76*a+phase,1.76)-.88;
 float u=(theta-phase)*streamPitch(id);
 vec2 shape=streamShape(id);
 float v=.46+.28*(b-.5)-streamLift(u,id);
 float h=shape.x+shape.y*(.5-v);
 vec3 pos=vec3(ring*sin(theta),h,ring*cos(theta));
 vec2 uv=diskProject(pos);
 vec2 film=uv;
 if(travel<1.){
   vec2 screen=vec2(widthView(),1.);
   film=(flightCenter()+(uv*screen-focusCenter())*(flightRadius()/lensSize()))/screen;
 }
 gl_Position=vec4((2.*film-1.)*vec2(1.,-1.),0.,1.);
 float blur=circleOfConfusion(observerR-pos.z)*size.y;
 if(blur>5.||any(greaterThan(abs(gl_Position.xy),vec2(1.03)))) {
   gl_Position=vec4(2.,2.,0.,1.);
   gl_PointSize=1.;
   return;
 }

 vec2 p=dustUV(theta,layer,id,h);
 vec4 dustLight=textureLod(streams,vec2(p.x,clamp(p.y,.018,.8)),1.);
 float pulse=arrival(ring);
 float rim=.11*(1.-dustLight.a)+.68*dustLight.r+.21*dustLight.g;
 vec2 ray=vec2(pos.x,eyeLift()-pos.y)/(observerR-pos.z);
 float visible=grainVisibility(ray,layer,id)*streamFade(layer);
 visible*=1.-smoothstep(.65,.87,abs(theta));
 float illumination=.19+incidentLight(layer,id,theta,h)*hotspot(theta);
 float glint=pow(.5+.5*sin(theta*(11.+7.*b)+TAU*a),4.);
 float flux=rim*visible*illumination*(.17+pow(d,4.)*(.511+1.46*glint));
 shade=mix(vec3(.94,.54,.27),vec3(1.,.876,.717),inflow(ring));
 shade*=flux*(1.+1.47*pulse)*(1.-smoothstep(1.,5.,blur));

 // The same orbit determines both position and motion blur.
 vec3 velocity=vec3(pos.z,.0,-pos.x)*apparentRate(k)-vec3(pos.x,0.,pos.z)*(drift*.666667/k);
 vec2 dv=(diskProject(pos+.021*velocity)-uv)*size;
 float mag=length(dv);
 glowAxis=dv/max(.0001,mag);
 kind=2.;
 float grain=(1.22+1.75*c)*size.y/675.;
 float trail=min(15.,mag*.76);
 flare=clamp(1.+trail/max(grain,.8),1.,12.);
 gl_PointSize=clamp(grain+trail,1.,25.);
}
`,f="/assets/veils-CUZXLj7J.webp",m={rail:{maps:{flecks:a},shared:e+t,surface:i},maps:{flecks:a,streams:f},shared:e+t+s,surface:o+l,points:{vertex:c,fragment:r,count:8192},rays:()=>n("near")};export{m as default};
