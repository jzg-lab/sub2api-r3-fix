const e=`#version 300 es
precision highp float;
precision highp int;
uniform sampler2D noiseMap,moonMap,oceanMap,weather,cities;
uniform vec2 res,orbit;
uniform float t,focus,viewY,wave;
uniform int scene;
const float PI=3.14159265,TAU=6.2831853;
const vec2 mid=vec2(360.,201.);

mat2 rot(float a){float s=sin(a),c=cos(a);return mat2(c,s,-s,c);}
float sq(float x){return x*x;}
float sat(float x){return clamp(x,0.,1.);}
float bell(float x){return exp(-x*x);}
float hash(float p){p=fract(p*.1031);p*=p+33.33;p*=p+p;return fract(p);}
float rand(vec2 p){vec3 q=fract(vec3(p.xyx)*vec3(.1031,.1030,.0973));q+=dot(q,q.yzx+33.33);return fract((q.x+q.y)*q.z);}
vec3 tex(vec2 p){return textureLod(noiseMap,p,0.).rgb;}
float noise(vec2 p){return tex(p).r;}
float ease(){return 1.-exp(-1.48*t);}

// Project the 720 x 402 reference plane with square pixels, including tall screens.
float scalePx(){return min(res.y/402.,res.x/(scene==0?370.:scene==1?315.:313.));}
float impulse(){return bell((wave-1.11)/.78)*smoothstep(0.,.44,wave);}
// The atmosphere, vehicle and constellations share a fixed orthographic view.
const float earthRadius=123.;
float discRadius(){
 float natural=earthRadius*mix(1.91,2.267,smoothstep(.66,1.20,res.x/res.y));
 return min(natural,.687*res.x/scalePx());
}
float earthLongitude(){return -.681-.0063*t+.202*orbit.x;}
float earthLatitude(){return .36+.16*orbit.y;}
float zoom(){
 if(scene==2)return discRadius()/earthRadius;
 float delta=scene==0?.23:.135;
 float magnify=scene==0?.60:mix(.687,.783,smoothstep(.64,1.42,res.x/res.y));
 return magnify*(1.-delta*(1.-ease())+.025*sin(t*.36)+.063*impulse());
}
vec2 center(){
 if(scene==0)return mid+vec2(67.*exp(-t*.77)+12.*cos(.13*t)-9.*impulse(),65.-18.*exp(-t*.69)-4.*cos(.13*t))+orbit*vec2(25,27);
 if(scene==1)return mid+vec2(11.*sin(.092*t),7.*sin(.107*t))+orbit*vec2(16.,10.);
 float radius=discRadius()*scalePx()/res.x;
 return mid+vec2(max(0.,.146+radius-focus)*res.x/scalePx(),0.);
}
float tilt(){
 if(scene==0)return mix(-1.105,-.556,smoothstep(.43,1.3,res.x/res.y))+.018*sin(.124*t)+orbit.y*.19;
 if(scene==1)return .34+.043*sin(.091*t)+.13*orbit.x;
 return -.285;
}
vec2 screenPos(vec2 q){return center()+zoom()*rot(tilt())*q;}

// The far limb drifts less than the moon. Keep the same silhouette for star occlusion.
vec3 parentFrame(vec2 pixel){
 float wide=smoothstep(.55,1.85,res.x/res.y);
 float R=mix(.83,1.56,wide), gap=78.*scalePx()/res.y;
 vec2 axis=vec2(.75,.66144);
 vec2 d=(pixel-vec2(focus,viewY)*res)/res.y-axis*(R+gap);
 d-=orbit*vec2(.011,.007)+vec2(.014*sin(.043*t),.008*cos(.057*t));
 return vec3(d,R);
}

// One distant light direction. Convert it into the tilted disk frame only for local shading.
vec3 sunAtEye(){
 if(scene==2)return normalize(vec3(-.904,-.39+.034*sin(.083*t),.025+.038*sin(.093*t)+.235*impulse()));
 float phase=scene==1?.215+.063*sin(.079*t)+.148*orbit.y+.59*impulse():.24;
 return normalize(vec3(-.797,-.604,phase));
}
vec3 localSun(){
 vec3 L=sunAtEye();
 return vec3(rot(-tilt())*L.xy,L.z);
}
// The ion tail points away from the Sun. Slow dust follows a progressively
// wider curved trail. Both vertex and fragment shaders share these axes.
vec2 tails(float u){
 float ion=.0028*u*sin(.023*u-2.7*t);
 float dusty=u*(.068+.000315*u/(1.+.00048*u))+.009*u*sin(.009*u-1.28*t);
 return vec2(ion,dusty);
}
`,n=`out vec4 outputColor;
vec3 pinpoint(vec2 p,float side,float brightness){
 vec2 k=floor(p/side);
 float power=rand(k+47.);
 vec2 d=mod(p,side)-(.118+.764*vec2(hash(power*347.),hash(power*1991.)))*side;
 float r=dot(d,d);
 float strength=pow(power,6.)*(.95+.05*cos(t*1.7+86.*power));
 float core=exp(-r*3.85)+.106*exp(-r*.52);
 float spikes=exp(-min(sq(d.x),sq(d.y))*6.-r*.16);
 return mix(vec3(.577,.732,1.),vec3(1.,.836,.59),hash(power*899.))*brightness*strength*(core+.12*strength*spikes);
}
vec3 sky(vec2 pos){
 vec2 p=pos-orbit*6.;
 vec2 v=rot(-.29)*(p-mid);
 vec3 cloud=tex(p*.0013);
 float band=bell(v.y*.013+1.3*(cloud.g-.5)+.35);
 vec3 haze=mix(vec3(.12,.21,.36),vec3(.36,.20,.115),cloud.r)*cloud.b*cloud.g*(.16+.93*band);
 vec3 pin=pinpoint(p,6.,.36)+pinpoint(p+44.,13.74,.72)+pinpoint(p,35.48,1.11);
 return vec3(.011,.017,.033)+haze*.54+pin;
}

vec2 globeUV(vec3 n,float a){return vec2(.5+(atan(n.x,n.z)+a)/TAU,.5+asin(clamp(n.y,-1.,1.))/PI);}
vec3 renderBody(vec2 q,vec2 pos,vec2 pixel,vec3 bg);
void main(){
 vec2 pixel=vec2(gl_FragCoord.x,res.y-gl_FragCoord.y);
 vec2 pos=(pixel-vec2(focus,viewY)*res)/scalePx()+mid;
 vec2 q=rot(-tilt())*(pos-center())/zoom();
 vec3 bg=sky(pos);
 vec3 c=renderBody(q,pos,pixel,bg);
 c=max(vec3(0.),c);
 c=min(c,.79)+.21*(1.-exp(-max(vec3(0.),c-.79)*4.9));
 outputColor=vec4(c,1.);
}
`;export{n as a,e as s};
