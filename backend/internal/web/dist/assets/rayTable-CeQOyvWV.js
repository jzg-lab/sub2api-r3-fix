const S=`const float recoilDelay=.245; // First recoil of the camera mount, in seconds.
float ignition(){
 float age=max(0.,wave-.094);
 return smoothstep(.0,.094,wave)*(.28*bell(age/.165)+.88*exp(-1.13*age))*(1.-smoothstep(1.62,2.47,wave));
}

// Both projections follow the same shadow and pivot as the camera moves in.
uniform float travel;
const float lensR=50.3;
const float ringLift=.126;
float discTilt(){return -.122/max(2.23,widthView())+.006*pivot.x;}
float lensSize(){return max(.72,widthView()*.419);}
vec2 axis(){
 float aspect=widthView();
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
`;function U(k="wide"){const s=k==="near",c=s?144:672,h=s?128:416,p=s?1/10.5:0,z=p**2*(1-2*p),x=3*h,n=2*Math.PI/x,f=new Uint8Array(c*h*2),v=new Uint8Array(s?0:c*2),i=t=>3*t*t-t;for(let t=0;t<c;t++){const m=(t+.5)/c,u=m-.34,d=(1+(s?m*m:Math.sign(u)*(u/(u<0?.34:.22))**2))*Math.sqrt(27);let e=p,r=s?Math.sqrt(Math.max(0,1/d**2-z)):1/d;for(let l=0;l<x;l++){if(l%3===0){const o=Math.round(131070*e),a=(t+l/3*c)*2;f[a]=o>>8,f[a+1]=o&255}const w=e,g=e+n*r/2,M=r+n*i(e)/2,b=e+n*M/2,y=r+n*i(g)/2,V=e+n*y,C=r+n*i(b);if(e+=n/6*(r+2*M+2*y+C),r+=n/6*(i(w)+2*(i(g)+i(b))+i(V)),e>.499){for(let o=Math.ceil((l+1)/3);o<h;o++){const a=(t+o*c)*2;f[a]=f[a+1]=255}break}if(e<=0){if(s)break;const o=(l+w/(w-e))*n/Math.PI-1,a=Math.round(65535*Math.max(0,Math.min(1,o)));v[t*2]=a>>8,v[t*2+1]=a&255;break}}}return{width:c,height:h,paths:f,bending:v}}export{S as p,U as r};
