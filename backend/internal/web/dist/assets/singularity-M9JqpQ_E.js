import{d as e}from"./deep-Cw8HApFQ.js";import{p as t}from"./pulse-DLQZqbos.js";import{d as a,f as n}from"./sky-renderer-Dk3P8cwX.js";import{r as s}from"./rayTable-B4K6DF4e.js";const o=`const float hA=.092;
float diskSlope(){return mix(.124+.044*gaze.y+.021*(gaze.y-pivot.y),.027,travel);}
out vec4 rendered;

// Null-geodesic table shared by the two cameras. Decode two successive
// intersections with the equatorial plane, in units G = M = c = 1.
float wideRadius(float x,float phi){
 vec2 data=textureLod(paths,vec2(x,phi/TAU+.5/float(textureSize(paths,0).y)),0.).rg;
 return 514./max(.001,dot(data,vec2(256.,1.)));
}
vec3 distantLights(vec2 s,float spacing,float sigma){
 vec2 cell=floor(s/spacing);
 float amp=rand2(cell);
 vec2 offset=.15+.70*vec2(rand(amp*470.),rand(amp*172.));
 vec2 delta=mod(s,spacing)-spacing*offset;
 float r2=dot(delta,delta);
 float light=pow(amp,8.)*(exp(-r2/sq(sigma))+.089*exp(-r2/(sq(sigma)*6.)));
 return mix(vec3(.783,.858,1.),vec3(1.,.828,.671),rand(2.2+191.*amp))*light;
}

vec3 background(vec2 dir,float b,float x){
 if(b<1.002)return vec3(.0017,.0016,.0021);
 vec2 delta=textureLod(bending,vec2(x,.5),0.).rg;
 float bend=dot(delta,vec2(256.,1.))/257.*PI;
 // Finite-distance source plane. The signed radius reverses parity for
 // secondary images. The dust and its stars use exactly the same deflection.
 float source=b-3.57*bend;
 vec2 pos=turn(hA)*dir*source*lensR;
 pos+=pivot*vec2(30.,16.)+vec2(13.*sin(time*.108),5.1*cos(time*.144));
 vec2 uv=turn(-.394)*pos;
 vec3 cloud=textureLod(dust,uv/vec2(558.,524.)+vec2(.354,.548),.71).rgb;
 vec3 grain=textureLod(flecks,uv*.0023,.65).rgb;
 float milky=bell((uv.y+31.+65.*(grain.r-.48))/50.);
 float dim=.26*cloud.b+.19*cloud.g+.10*cloud.r;
 vec3 field=vec3(.009,.010,.014)+vec3(.712,.682,.641)*dim*(.246+milky*.84)*(.34+grain.g);
 vec3 stars=distantLights(pos,5.9,.39)*.443+distantLights(pos+19.,14.2,.51)*.787+
            distantLights(pos+61.,37.6,.674)*.97;
 if(panel>0){
  field+=caustics(pos,39.)*2.38+caustics(pos+22.,52.)*2.46;
  stars*=daylight?2.4:3.36;
  field+=vec3(.925,.715,.603)*.17*bell((b-1.72)/.54)*(.30+grain.g);
 }
 field+=stars*(.43+.65*milky);
 return field*smoothstep(1.09,1.6,b);
}

// A circular emitter, including gravitational redshift and line-of-sight
// Doppler shift. Track the inner material with the camera. Crossfade
// adjacent samples of the shear so even long orbits keep their structure.
vec3 flow(float r,float az,float lambda,float blur){
 if(r<5.94||r>46.)return vec3(0.);
 float rate=1./(r*sqrt(r));
 float g=sqrt(1.-3./r)/(1.-lambda*rate);
 float u=fract(time*.113),v=fract(u+.5);
 float spin=(.008-.335*rate)/.113;
 blur+=1.46*smoothstep(8.,25.,r);
 vec2 st=vec2(az/TAU-(panel>0?.046:.026)*time,.83*log(r)+.023*r);
 vec2 a=st-vec2(spin*(u-.5),0.);
 vec2 b=st-vec2(spin*(v-.5),0.);
 float mixW=sq(cos(PI*u));
 vec3 f=mix(textureLod(flecks,a,blur).rgb,textureLod(flecks,b,blur).rgb,mixW);
 vec2 ridge=vec2(-.32*log(r),.257*r+.035*(f.r-.5));
 float streak=mix(textureLod(flecks,ridge+vec2(a.x,0.),blur+.38).g,
                  textureLod(flecks,ridge+vec2(b.x,0.),blur+.38).g,mixW);
 float heat=.139+.96*f.r+.75*streak+.21*f.b;
 if(panel>0)heat*=.71+.62*f.g+.59*(streak-.5);
 float profile=smoothstep(5.97,7.33,r)*pow(7.45/max(7.31,r),2.34)*(1.-smoothstep(32.,46.,r));
 float flux=3.75*profile*sq(g*g);
 // Camera response to bolometric flux. The near side obscures starlight.
 float glow=flux*heat/(1.+.68*flux);
 vec3 temperature=mix(vec3(1.,.658,.479),vec3(1.,.955,.883),sat((g-.462)*1.08-.008*(r-8.)));
 return temperature*glow;
}

vec3 wide(vec2 p){
 float b=max(.0001,length(p)/lensR);
 vec2 dir=p/(b*lensR);
 float x=.34+(b<1.?-.34:.22)*sqrt(abs(b-1.));
 vec3 c=background(dir,b,x);
 float d=abs(b-1.);
 float slope=diskSlope();
 // Reproject the entire ray hitting the disk, keeping the shadow on the optical axis.
 if(travel>0.){
   float lift=(ringLift/lensSize()+.13)*smoothstep(.14,.72,travel);
   p.y+=lensR*lift*(1.-smoothstep(.35,.94,abs(p.y)/lensR));
   b=max(.0001,length(p)/lensR);
   dir=p/(b*lensR);
   x=.34+(b<1.?-.34:.22)*sqrt(abs(b-1.));
 }
 float phi=atan(slope,dir.y);
 float az=atan(dir.x*sin(phi),cos(phi)*sqrt(1.+slope*slope));
 float lambda=-sqrt(27.)*b*dir.x*inversesqrt(1.+slope*slope);
 float r=wideRadius(x,phi);
 float second=wideRadius(x,phi+PI);
 float approaching=.5-.5*dir.x;
 float pulse=ignition();
 float opacity=smoothstep(5.95,7.2,r)*(1.-smoothstep(14.,37.,r));
 float boost=.84+.33*approaching;
 // A small orbit change moves the textured front surface more than
 // the hole. Impact parameters and the common centre do not move apart.
 az+=.176*(gaze.x-pivot.x)*smoothstep(-.042,.107,dir.y);
 vec3 nearDisk=flow(r,az,lambda,.42);
 if(r>5.6&&r<47.){
   // Resolve a finite vertical footprint at grazing incidence.
   float spread=.012/max(b,.42);
   float upper=wideRadius(x,max(0.,phi-spread));
   float lower=wideRadius(x,min(PI-.016,phi+spread));
   nearDisk=.56*nearDisk+.22*(flow(upper,az,lambda,.82)+flow(lower,az,lambda,.82));
 }
 vec3 farDisk=flow(second,az+PI,lambda,1.32);
 c=c*(1.-opacity)+(.814*nearDisk+.468*farDisk*(1.-.64*opacity))*(1.+.64*pulse);
 // Optical glare and the narrow bundle of multiply imaged disc paths.
 vec3 warmWhite=vec3(1.,.833,.713);
 float width=.0046+.62*sceneHeight()/(size.y*lensR);
 float ring=.54*bell(d/width)+.162*exp(-d*38.)+.061*exp(-d*6.);
 c+=warmWhite*ring*boost*(1.+.52*pulse)*(1.-.98*opacity);
 float y=p.y-11.8*(slope/.124);
 float crossGlow=bell(y/(8.+.071*abs(p.x)))*exp(-abs(p.x)*.008);
 float halo=bell((b-1.33)/.48)*smoothstep(.52,1.,b);
 float left=exp(-length(p-vec2(-72.,9.))*.023);
 c+=warmWhite*(.143*halo*sq(boost)+.173*crossGlow*boost+.281*left)*(1.+1.43*pulse);
 float t=wave-recoilDelay;
 float wavefront=bell((b-1.06-2.21*t)/.51)*smoothstep(.0,.21,t)*(1.-smoothstep(.58,2.16,t));
 c+=warmWhite*(.155*wavefront+.117*pulse*bell((b-1.)/.61));
 return c;
}
void main(){
 vec2 uv=gl_FragCoord.xy/size;
 uv.y=1.-uv.y;
 vec2 p=(uv*vec2(widthView(),1.)-flightCenter())*(lensR/flightRadius());
 vec3 c=wide(turn(-mix(hA,discTilt(),smoothstep(.0,.75,travel)))*p);
 c*=1.-.25*smoothstep(.38,.77,length(uv-.5));
 rendered=vec4(eclipse(c,length(p)/lensR,1.),1.);
}
`,p={maps:{flecks:n,dust:a},shared:e+t,surface:o,rays:()=>s("wide")};export{p as default};
