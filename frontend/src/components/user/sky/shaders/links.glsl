// Two inclined shells. Each plane is offset in longitude and orbital phase.
out vec3 shade;
flat out float kind;
out float flare;
out vec2 glowAxis;
void main(){
 int row=gl_VertexID/72;
 float plane=float(row%24);
 float i=float(gl_VertexID%72);
 bool outer=row>=24;
 float radius=outer?1.072:1.047;
 float inc=radians(outer?53.:43.);
 float node=TAU*(plane+(outer?.5:0.))/24.-.202*orbit.x;
 float speed=.056*inversesqrt(radius*radius*radius);
 float a=speed*t+TAU*(i+float(row)*(11./24.))/72.;
 // Equatorial frame projected with the same view as the terrain.
 vec3 start=vec3(0.,0.,1.),tangent=vec3(cos(inc),-sin(inc),0.);
 vec3 n=start*cos(a)+tangent*sin(a),v=tangent*cos(a)-start*sin(a);
 n.xz=rot(-node)*n.xz; v.xz=rot(-node)*v.xz;
 n.yz=rot(-earthLatitude())*n.yz; v.yz=rot(-earthLatitude())*v.yz;
 n.xy=rot(tilt())*n.xy; v.xy=rot(tilt())*v.xy;
 vec3 p=n*radius,sun=sunAtEye();
 // Occultation and the Earth's shadow are independent.
 float seen=p.z<0.?smoothstep(.999,1.003,length(p.xy)):1.;
 if(dot(p,sun)<0.)seen*=smoothstep(.985,1.018,length(cross(p,sun)));
 float seed=hash(float(gl_VertexID)+22.);
 // Track the sun with a small attitude change, then reflect toward the viewer.
 float pitch=(outer?.826:-.772)+.176*sin(.135*t+node*2.)+.059*(seed-.5);
 vec3 normal=n*cos(pitch)+v*sin(pitch);
 vec3 halfway=normalize(sun+vec3(0.,0.,1.));
 float glint=seen*smoothstep(.959,.998,dot(normal,halfway));
 if(glint<.003){gl_Position=vec4(2.,2.,0.,1.);gl_PointSize=1.;return;}
 // Neighboring panels cross the reflection angle a little apart.
 float lobe=sin(t*(1.1+.24*cos(node*3.))+node*5.+i*.316+.36*seed);
 float flash=glint*bell(3.78*lobe);
 vec2 uv=vec2(focus,viewY)+(center()-mid+p.xy*discRadius())*scalePx()/res;
 gl_Position=vec4((2.*uv-1.)*vec2(1,-1),0.,1.);
 gl_PointSize=max(3.1,2.03*scalePx())*(1.+.335*flash);
 shade=vec3(.675,.836,1.)*(.465*glint+1.26*flash)*(.79+.37*seed);
 kind=0.;flare=0.;glowAxis=vec2(1.,0.);
}
