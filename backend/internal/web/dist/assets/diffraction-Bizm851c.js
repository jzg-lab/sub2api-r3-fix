const n=`#version 300 es
precision highp float;
in vec3 shade;
flat in float kind;
in float flare;
in vec2 glowAxis;
out vec4 rendered;
void main(){
 vec2 uv=gl_PointCoord*2.-1.;
 float r=dot(uv,uv);
 float v=exp(-r*4.7);
 vec3 c=shade;
 if(kind>2.5){
   vec2 p=abs(uv);
   float star=exp(-sqrt(r)*33.)+.36*exp(-r*32.)+.064*exp(-r*4.8);
   float wings=exp(-min(p.x,p.y)*78.-4.7*sqrt(r));
   float spikes=exp(-abs(p.x-p.y)*77.-11.*sqrt(r));
   v=star+(.33+.49*flare)*wings+.23*flare*spikes;
   v+=.195*exp(-p.y*188.-3.84*p.x)*flare;
   c+=vec3(.55)*exp(-r*317.)*flare;
 }else if(kind>1.5){
    vec2 k=vec2(dot(glowAxis,uv),dot(vec2(-glowAxis.y,glowAxis.x),uv)*flare);
    v=exp(-dot(k,k)*4.7);
 }else if(kind>.5){
   vec2 p=abs(uv);
   float crossLight=exp(-min(p.x,p.y)*57.-3.87*sqrt(r));
   float diagonal=exp(-abs(p.x-p.y)*61.-6.4*sqrt(r));
   v=exp(-r*175.)+.22*exp(-r*18.)+.061*exp(-r*4.3);
   v+=(.43+flare*.55)*crossLight+.31*flare*diagonal;
   c+=vec3(1.)*.61*exp(-r*94.)*flare;
 }
 rendered=vec4(c*v,kind<0.?min(.85,v*flare):1.);
}
`;export{n as d};
