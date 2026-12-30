import{s as e,a as n}from"./system-kupBWGqB.js";import{p as o}from"./probe-B6mH01Oy.js";import{r as t}from"./rings-IUN1R3K0.js";import{d as a}from"./diffraction-Bizm851c.js";import{f as r}from"./sky-renderer-Dk3P8cwX.js";const c=`vec3 satelliteWorld(vec2 q,vec3 bg){
 float R=127.,r=length(q);
 vec3 L=localSun();
 vec3 c=bg;
 vec3 N=vec3(q/R,sqrt(max(0.,1.-sq(r/R))));
 float phase=dot(L,N);
 vec3 rim=vec3(1.,.63,.32);
 if(r<R+1.){
   vec3 m=N;
   float latitude=.18+.14*orbit.y;
   m.yz=rot(latitude)*m.yz;
   vec2 uv=globeUV(m,-.32+.042*t+.21*orbit.x);
   float irradiance=sat(phase);
   // LROC albedo and LOLA relief share a single R8 atlas. Avoid filtering across the poles.
   float w=float(textureSize(moonMap,0).x);
   float lod=clamp(log2(w/(TAU*R*zoom()*scalePx()*max(.23,N.z))),0.,4.);
   uv.y=clamp(.5*uv.y,.012,.488);
   float stone=max(.08,1.22*textureLod(moonMap,uv,lod).r-.124);
   uv.y+=.5;
   vec2 e=vec2(1./w,0.);
   vec2 grad=vec2(textureLod(moonMap,uv-e,lod).r-textureLod(moonMap,uv+e,lod).r,
                  textureLod(moonMap,uv-e.yx,lod).r-textureLod(moonMap,uv+e.yx,lod).r);
   grad.x/=max(.39,length(m.xz));
   vec3 east=normalize(vec3(m.z+.00001,0.,-m.x));
   vec3 normal=normalize(m+1.17*(grad.x*east+grad.y*cross(m,east)));
   normal.yz=rot(-latitude)*normal.yz;
   float b=dot(L,normal)*smoothstep(-.15,.04,phase);
   float bounce=sat(dot(normal.xy,rot(-tilt())*vec2(.75,.66144)));
   c=stone*(vec3(.106,.137,.192)+vec3(.045,.141,.25)*bounce+vec3(1.73,1.41,1.18)*pow(sat(b),.71));
   c+=rim*pow(max(0.,1.-N.z),3.)*irradiance*.67;
   c=mix(c,bg,smoothstep(R-1.,R+1.,r));
 }
 c+=rim*max(0.,phase)*(.32*exp(-abs(r-R)*.5)+.29*exp(-abs(r-R)*.108));
 return c;
}

// The illuminated edge of the parent world passes behind the small cratered satellite.
vec3 parentWorld(vec3 bg,vec2 pixel){
 vec2 p=pixel/res;
 vec3 frame=parentFrame(pixel);
 vec2 d=frame.xy;
 float R=frame.z;
 float h=length(d)-R;
 if(h>.24)return bg;
 vec3 blue=vec3(.20,.471,.917);
 vec3 L=sunAtEye();
 vec3 c=bg;
 float shine=bell((p.y-.356)/.47);
 if(h<.003){
   vec3 n=vec3(d/R,sqrt(sat(1.-dot(d,d)/sq(R))));
   vec3 m=n;
   m.xy=rot(-.29)*n.xy;
   vec2 uv=globeUV(m,.012*t);
   float day=sat(dot(n,L));
   vec3 water=textureLod(oceanMap,uv,.36).rgb;
   vec3 cloud=textureLod(oceanMap,uv*2.+vec2(.23+.002*t,.238),.48).rgb;
   vec3 high=tex(uv*vec2(6.,4.)+vec2(.003*t,.04));
   vec3 coast=mix(water,vec3(.79,.88,1.),smoothstep(.31,.97,cloud.r+.17*high.g));
   float spec=pow(sat(dot(normalize(L+vec3(0.,0.,1.)),n)),90.);
   c=(.015+.277*day)*coast*(.61+.39*high.r);
   c+=blue*(.026+.24*exp(11.*h)+.144*spec)*(.18+day);
   c*=1.-smoothstep(-.003,.002,h);
   c+=bg*smoothstep(-.003,.002,h);
 }
 float z=abs(h);
 c+=blue*(.13*exp(-z*18.)+.323*exp(-z*71.))*(.26+.87*shine);
 c+=vec3(.45,.56,.68)*exp(-z*317.)*(.22+shine);
 c+=vec3(.348,.347,.326)*exp(-length(vec2(h,p.y-.248))*28.);
 return c;
}

vec3 renderBody(vec2 q,vec2 pos,vec2 pixel,vec3 bg){
 vec3 c=satelliteWorld(q,parentWorld(bg,pixel));
 return surveyor(c,pixel/res,res,orbit,t,vec2(mix(.787,.607,smoothstep(.7,1.78,res.x/res.y)),.168),.48,.6,vec3(.72,.86,1.));
}
`,s="/assets/lro-vXPKqpi0.webp",l="/assets/ocean-BWYCvJ13.webp",x={maps:{noiseMap:r,moonMap:s,oceanMap:l},shared:e,surface:n+o+c,points:{vertex:t,fragment:a,count:360}};export{x as default};
