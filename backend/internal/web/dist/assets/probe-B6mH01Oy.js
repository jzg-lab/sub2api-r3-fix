const e=`// A survey craft for scale. Project the bank and foreshortening of its
// articulated panels, then shade the silhouette, hull and engine lights.
vec3 surveyor(vec3 bg, vec2 uv, vec2 resolution, vec2 head, float seconds,
              vec2 route, float span, float phase, vec3 tint) {
 float a=seconds*.17+phase;
 float width=max(15.,min(resolution.x*.028,resolution.y*.054))*span;
 vec2 path=route+vec2(.075*sin(a*.58),.024*sin(a*1.6+.2))+
           vec2(.035,.048)*head;
 vec2 px=(uv-path)*resolution/width;
 if(max(abs(px.x),abs(px.y))>1.3)return bg;
 float bank=-.29+.46*sin(a*1.2)+.08*head.x;
 float cb=cos(bank),sb=sin(bank);
 vec2 q=mat2(cb,-sb,sb,cb)*px;
 float yaw=.15+.32*cos(a*.68);
 float angle=sin(yaw);
 float side=sign(q.x);
 float x=abs(q.x);
 float aa=clamp(.65/width,.009,.12);
 float fold=.75+.22*cos(1.37*a+side*1.3);
 float u=x/(fold+.13*side*angle);
 float h=(q.y+.08+side*.12*angle+u*.24)/(1.+.23*side*cos(a));
 float edge=max(max(u-.95,.12-u),max(-h-.13+.11*u,h-.19+.19*u));
 float hull=max(max(-q.y-.46,q.y-.29),x-.114*min(1.,(q.y+.46)*4.2));
 float body=min(hull,edge);
 vec3 plate=vec3(.032,.036,.048)+vec3(.26,.275,.285)*
          (.16+.44*step(.0,h)+.20*step(0.,side))*(.72+.28*sin(25.*u));
 if(hull<edge)plate=mix(vec3(.028,.036,.047),vec3(.27,.28,.325),smoothstep(-.06,.04,-q.x));
 float rim=exp(-abs(body)*width*1.32);
 float light=clamp(.26+1.02*dot(vec2(-.95,-.71),q),.02,1.);
 vec3 c=mix(bg,plate,1.-smoothstep(-aa,aa,body));
 c+=tint*rim*light;
 float gleam=exp(-dot(q-vec2(-.063,-.17),q-vec2(-.063,-.17))*78.);
 c+=tint*gleam*(.45+.4*sin(a*2.));
 vec2 nozzle=q-vec2(.0,.28);
 vec2 engines=vec2(abs(nozzle.x)-.075,nozzle.y);
 float exhaust=.5+.28*sin(a*2.)+.14*sin(1.77*seconds);
 c+=vec3(.58,.77,1.)*(exp(-dot(engines,engines)*130.)*1.55+
    .54*exp(-abs(nozzle.x)*9.-abs(nozzle.y-.14)*5.))*exhaust;
 return c;
}
`;export{e as p};
