#version 300 es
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
