const R=`// Sparse sources use the same bent ray as the background, including the secondary image.
vec3 caustics(vec2 p,float spacing){
 vec2 cell=floor(p/spacing);
 float seed=rand2(cell);
 vec2 d=(fract(p/spacing)-.19-.62*vec2(rand(seed+91.7),rand(seed+11.43)))*spacing;
 float v=length(d);
 float glare=exp(-v*1.29)+.092*exp(-v*.30);
 float spike=exp(-min(abs(d.x),abs(d.y))*3.38-v*.31);
 float pulse=pow(sin01(time*(.45+.48*seed)+seed*474.),7.);
 float strength=pow(seed,5.)*(.48+1.52*pulse);
 return mix(vec3(.714,.817,1.),vec3(1.,.82,.56),seed)*strength*(1.-smoothstep(.15,.29,v/spacing))*(glare+.75*spike);
}

const float recoilDelay=.245; // First recoil of the camera mount, in seconds.
float ignition(){
 float age=max(0.,wave-.094);
 return smoothstep(.0,.094,wave)*(.28*bell(age/.165)+.88*exp(-1.13*age))*(1.-smoothstep(1.62,2.47,wave));
}

// Both projections follow the same shadow and pivot as the camera moves in.
uniform float travel;
const float lensR=50.3;
const float ringLift=.126;
float discTilt(){return (panel>0?-.067:-.122/max(2.23,widthView()))+.006*pivot.x;}
float lensSize(){return panel>0?widthView()*.238:max(.72,widthView()*.419);}
vec2 axis(){
 float aspect=widthView();
 if(panel>0)return vec2(aspect*focus,viewY)+pivot*vec2(.034,.033);
 float compact=1.-smoothstep(.77,1.53,aspect);
 float x=mix((aspect<1.?.50:.52)*aspect,lensSize()+.091*aspect,compact);
 return vec2(x+.034*pivot.x,(aspect<1.?.54:.56)+.012+.033*pivot.y+.016*compact);
}
vec2 focusCenter(){return axis()+vec2(.0,ringLift);}
vec2 flightCenter(){
 return mix(horizon()*vec2(widthView(),1.),focusCenter(),travel);
}
float flightRadius(){
 return mix(lensR/sceneHeight(),lensSize(),travel);
}
`;function U(k="wide"){const o=k==="near",c=o?144:672,f=o?128:416,v=o?1/10.5:0,V=v**2*(1-2*v),g=3*f,n=2*Math.PI/g,p=new Uint8Array(c*f*2),h=new Uint8Array(o?0:c*2),i=e=>3*e*e-e;for(let e=0;e<c;e++){const d=(e+.5)/c,u=d-.34,w=(1+(o?d*d:Math.sign(u)*(u/(u<0?.34:.22))**2))*Math.sqrt(27);let t=v,r=o?Math.sqrt(Math.max(0,1/w**2-V)):1/w;for(let l=0;l<g;l++){if(l%3===0){const a=Math.round(131070*t),s=(e+l/3*c)*2;p[s]=a>>8,p[s+1]=a&255}const m=t,x=t+n*r/2,b=r+n*i(t)/2,M=t+n*b/2,y=r+n*i(x)/2,z=t+n*y,S=r+n*i(M);if(t+=n/6*(r+2*b+2*y+S),r+=n/6*(i(m)+2*(i(x)+i(M))+i(z)),t>.499){for(let a=Math.ceil((l+1)/3);a<f;a++){const s=(e+a*c)*2;p[s]=p[s+1]=255}break}if(t<=0){if(o)break;const a=(l+m/(m-t))*n/Math.PI-1,s=Math.round(65535*Math.max(0,Math.min(1,a)));h[e*2]=s>>8,h[e*2+1]=s&255;break}}}return{width:c,height:f,paths:p,bending:h}}export{R as p,U as r};
