const e=`#version 300 es
precision highp float;
precision highp int;
uniform sampler2D flecks, cells, spiral, lanes, dust, paths, bending;
uniform vec2 size;
uniform float time, focus;
uniform int tier;
uniform bool daylight;
uniform int panel; // 0 membership, 1 console panorama, 2 vertical detail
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
 if(panel>0&&tier==3)return 84.;
 if(panel>0&&tier==5)return 176.;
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
 vec3 light=min(lo,.73)+.27*(1.-exp(-3.71*max(lo-.73,0.)));
 if(!daylight)return light;
 // Ink density peaks in the midtones. The hottest edges reflect the paper.
 float value=dot(light,vec3(.32,.48,.20));
 if(tier==3){
   vec3 ink=mix(vec3(.96,.382,.164),vec3(1.,.742,.27),smoothstep(.36,.85,value));
   return mix(vec3(1.),ink,smoothstep(.087,.695,value)*(1.-.78*smoothstep(.783,.992,value)));
 }
 if(tier==4){
   // Let dust shade the arms without staining the warm nucleus.
   float blue=light.b-light.r;
   float arm=smoothstep(-.09,.244,blue);
   vec3 pigment=mix(vec3(.982,.895,.741),vec3(.194,.383,.687),arm);
   float density=(1.-exp(-2.52*(value+.19*blue)))*smoothstep(.0,.163,value);
   return mix(vec3(1.),pigment,density*(1.-.93*smoothstep(.59,.994,value)));
 }
 vec3 gold=mix(vec3(.554,.451,.344),vec3(.992,.793,.489),smoothstep(.23,.91,value));
 return mix(vec3(1.),gold,smoothstep(.09,.632,value)*(1.-.66*smoothstep(.79,1.,value)));
}
vec3 eclipse(vec3 c,float radius,float transmission){
 vec3 light=soften(c);
 if(!daylight)return light;
 float shadow=(1.-smoothstep(.957,1.,radius))*(1.-smoothstep(.132,.49,c.r));
 return mix(light,vec3(.141,.144,.187),shadow*transmission*(1.-.067*radius));
}
`;export{e as d};
