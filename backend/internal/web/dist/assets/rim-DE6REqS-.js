import{d as e}from"./deep-Cw8HApFQ.js";import{p as t}from"./pulse-DLQZqbos.js";import{f as o}from"./sky-renderer-Dk3P8cwX.js";const s=`out vec4 rendered;

// Blend two time windows so shear does not wind the dust into solid rings.
float stream(float angle,float d,float age){
 float speed=.067/pow(1.+max(0.,d),1.5);
 float a=angle-.030*time-speed*age;
 vec2 uv=vec2(2.*a+.16*d,.42*log(1.+max(0.,d)));
 vec3 eddy=texture(flecks,uv*vec2(.5,1.73),-1.5).rgb;
 uv.y+=.021*(eddy.g-.48);
 vec3 fiber=texture(flecks,uv*vec2(1.,3.1),-1.85).rgb;
 float rope=texture(flecks,uv*vec2(2.,6.4)+fiber.rg*.009,-2.).r;
 return pow(sat(.77*eddy.r+.65*fiber.g+.45*rope-.17),3.);
}

void main(){
 vec2 uv=gl_FragCoord.xy/size;
 uv.y=1.-uv.y;
 const float radius=.084;
 vec2 p=turn(.72)*((uv-vec2(focus,viewY))*vec2(widthView(),1.)-.004*pivot)/radius;
 float r=length(p);
 vec2 dir=p/max(.001,r);
 float cut=r-1.;
 vec3 pearl=vec3(1.,.905,.794),gold=vec3(1.,.613,.303);
 // The far side folds over the shadow. The near side crosses in front.
 const float pitch=.205;
 vec2 plane=dir/vec2(1.,pitch);
 float sine=inversesqrt(max(.0001,dot(plane,plane)));
 float cosine=plane.y*sine*sqrt(1.-pitch*pitch);
 // Beloborodov approximation, in units of the shadow radius (3 sqrt(3) M).
 float bend=.19245*sq(1.-cosine);
 float d=r*r/max(.0001,sqrt(sq(r*sine)+bend*bend)+bend)-.873;
 float a=atan(plane.y,-plane.x)/TAU;
 float t=fract(time/5.),v=fract(t+.5);
 float dust=mix(stream(a,d,5.*(t-.5)),stream(a,d,5.*(v-.5)),sq(cos(PI*t)));
 float doppler=.53+.61*sat(-dir.x);
 float density=smoothstep(-.18,.09,d)*exp(-max(0.,d)*.86);
 float hot=doppler*density*(.185+1.46*dust+.24*bell((d-.18)/.139));
 vec3 color=mix(gold,pearl,sat(hot)) * hot;
 // Narrow lensed light and sparse background stars share the same shadow.
 float cover=smoothstep(-.17,.07,d)*(1.-smoothstep(.28,3.22,d))*smoothstep(-.34,.01,p.y);
 float width=.84/(size.y*radius);
 vec3 arc=pearl*(1.6*bell(cut/width)+.45*bell(cut/.038)+.25*bell(cut/.11));
 float glow=(1.-cover)*(1.-.71*smoothstep(-.12,.78,dir.y));
 arc+=gold*(.211*bell((cut-.07)/.31)+.36*bell((cut-.079)/.063)*dust);
 color+=arc*glow*doppler;
 vec2 lens=p*(1.-1./max(.01,r*r))*106.+vec2(.77*time,0.);
 vec3 stars=caustics(lens+832.,40.)*2.05+caustics(lens+35.,21.)*.82;
 color+=smoothstep(.13,.48,cut)*stars*(1.-cover)*.71;
 color*=1.-smoothstep(.23,.49,abs(uv.y-.5));
 rendered=vec4(eclipse(color,r,.95*(1.-cover)),1.);
}
`,l={maps:{flecks:o},shared:e+t,surface:s};export{l as default};
