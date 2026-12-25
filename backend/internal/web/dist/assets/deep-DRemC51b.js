const e=`#version 300 es
precision highp float;
precision highp int;
uniform sampler2D flecks, cells, spiral, lanes, dust, paths, bending;
uniform vec2 size;
uniform float time, focus;
uniform int tier;
uniform vec2 gaze,pivot;
uniform float wave,viewY,sweep;
const float PI=3.14159265359, TAU=6.28318530718;
const vec3 warm=vec3(1.,.51,.13), ice=vec3(.46,.69,1.);
float sat(float v){return clamp(v,0.,1.);}
float sq(float v){return v*v;}
float bell(float v){return exp(-v*v);}
float sin01(float v){return .5+.5*sin(v);}
float rand(float n){
  vec3 p=fract(vec3(n)*vec3(.1031,.103,.0973));
  p+=dot(p,p.yzx+33.33);
  return fract((p.x+p.y)*p.z);
}
float rand2(vec2 xy){
 vec3 p=fract(vec3(xy.xyx)*vec3(.1031,.1030,.0973));
 p+=dot(p,p.yzx+33.33);
 return fract((p.x+p.y)*p.z);
}
mat2 turn(float a){float s=sin(a),c=cos(a);return mat2(c,s,-s,c);}
vec3 noise3(vec2 p){return textureLod(flecks,p,0.).rgb;}
float noise1(vec2 p){return textureLod(flecks,p,0.).r;}
float widthView(){return size.x/size.y;}
float lowWindow(){return 1.-smoothstep(.81,1.61,widthView());}
float sceneHeight(){
 float portrait=1.-smoothstep(.45,.94,widthView());
 if(tier>=5)return mix(257.,344.,lowWindow());
 if(tier==3)return mix(128.,204.,portrait);
 return (mix(213.,235.,lowWindow())+97.*portrait)*(1.+.008*sin(time*.29));
}
vec2 horizon(){
 vec2 offset=gaze*vec2(11.,7.);
 if(tier>=5)offset=pivot*vec2(7.,3.);
 float y=tier==4?.439:tier==3?.45:.49;
 return vec2(focus,(viewY>.0?viewY:y))+offset/(vec2(widthView(),1.)*sceneHeight());
}
vec2 sceneUV(vec2 p){return horizon()+p/(vec2(widthView(),1.)*sceneHeight());}
vec3 soften(vec3 c){
 vec3 lo=max(c,vec3(0.));
 return min(lo,.73)+.27*(1.-exp(-3.71*max(lo-.73,0.)));
}
`;export{e as d};
