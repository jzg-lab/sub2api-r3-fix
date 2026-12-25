out vec3 shade;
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
