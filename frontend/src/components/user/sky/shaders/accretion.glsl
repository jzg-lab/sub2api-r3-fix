// Distances are in disk radii. Use r^(3/2) for the inward drift so the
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
