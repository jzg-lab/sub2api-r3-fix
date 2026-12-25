out vec4 outputColor;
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
