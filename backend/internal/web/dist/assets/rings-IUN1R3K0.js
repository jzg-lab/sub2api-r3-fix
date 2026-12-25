const e=`out vec3 shade;
flat out float kind;
out float flare;
out vec2 glowAxis;
void main(){
 float i=float(gl_VertexID);
 float a=hash(i+82.),b=hash(i*1.7+832.),k=hash(i+87.14),v=hash(i*3.31+1.4);
 vec2 p=vec2(-50.);
 float size=2.;
 kind=0.;flare=0.;glowAxis=vec2(1.,0.);shade=vec3(0.);
 if(scene==0){
  float u=fract(k+.49*t/(1.+.8*a));
  float r=730.*u;
  vec2 axes=tails(r);
  vec3 P=vec3(r,(b-.5)*((a>.44?.21:.06)*r+9.)+(a>.44?axes.y:axes.x),(v-.5)*u*590.);
  p=screenPos(P.xy*970./(970.-P.z));size=1.15+2.26*v;
  shade=mix(vec3(.35,.83,1.),vec3(1.,.72,.48),step(.44,a))*(.25+.5*v)*(1.-u);
 }else{
  p=vec2(a*780.-30.,b*402.)+orbit*6.;
  size=1.3+6.*pow(v,9.);
  shade=vec3(.97,.76,.54)*k*.74*(.52+.48*sin(3.*t+v*7.));
  vec3 parent=parentFrame(vec2(focus,viewY)*res+(p-mid)*scalePx());
  if(length(p-center())<128.*zoom()||length(parent.xy)<parent.z)shade*=0.;
 }

 vec2 uv=vec2(focus,viewY)+(p-mid)*scalePx()/res;
 gl_Position=vec4((2.*uv-1.)*vec2(1,-1),.0,1.);
 gl_PointSize=max(1.,size*scalePx());
}
`;export{e as r};
