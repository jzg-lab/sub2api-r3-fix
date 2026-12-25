#version 300 es
precision highp float;
in vec3 shade;
flat in float kind;
in float flare;
in vec2 glowAxis;
out vec4 rendered;
void main(){
 vec2 uv=gl_PointCoord*2.-1.;
 float d=dot(uv,uv);
 vec3 color=shade*exp(-d*4.4);
 if(kind==2.){
   vec2 a=vec2(dot(uv,glowAxis),dot(uv,vec2(-glowAxis.y,glowAxis.x))*flare);
   color=shade*exp(-dot(a,a)*4.4);
 }else if(kind>3.5){
   float spark=1.67*exp(-d*322.);
   float haze=.54*exp(-d*73.)+.21*exp(-d*12.)+.058*exp(-d*4.);
   vec2 p=abs(uv);
   float diffraction=exp(-sqrt(d)*4.4-min(p.x,p.y)*61.);
   color=shade*(spark+haze+1.07*diffraction*flare)+.46*spark;
 }
 rendered=vec4(color,1.);
}
