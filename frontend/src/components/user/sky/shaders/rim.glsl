out vec4 rendered;

// Oblique view down the axis. Wind the filaments in two alternating time
// windows so Keplerian shear never stretches a feature into a solid ring.
vec3 stream(float angle,float d,float age){
 float speed=.054/pow(1.+max(0.,d),1.5);
 float a=angle-.023*time-speed*age;
 vec2 uv=vec2(2.73*a+.34*d,1.26*d);
 vec3 eddy=noise3(uv*vec2(.63,.48));
 uv.y+=.032*(eddy.g-.48)+.009*sin(45.*a+d*3.);
 vec3 fiber=noise3(uv*vec2(1.4,2.7));
 float rope=noise1(uv*vec2(.59,3.6)+fiber.rg*.009);
 return vec3(eddy.r,fiber.g,rope);
}

void main(){
 vec2 uv=gl_FragCoord.xy/size;
 uv.y=1.-uv.y;
 vec2 p=(uv-vec2(focus,viewY))*vec2(widthView(),1.)-.004*pivot;
 vec2 disk=turn(-.42)*p;
 disk.x*=1.19;
 disk.y*=.79;
 float r=length(p)/.176;
 float a=atan(disk.y,-disk.x)/TAU;
 float d=mix(r,length(disk)/.176,smoothstep(.94,1.49,r)) - 1.;
 float t=fract(time/5.);
 float v=fract(t+.5);
 vec3 material=mix(stream(a,d,5.*(t-.5)),stream(a,d,5.*(v-.5)),sq(cos(PI*t)));
 vec3 pearl=vec3(1.,.905,.794),gold=vec3(1.,.708,.41);
 float doppler=.144+.91*bell((a+.014)*5.6);
 float cut=r-1.;
 vec3 arc=pearl*(1.74*bell(cut/.0065)+.44*bell(cut/.028)+.18*bell(cut/.105));
 float dust=pow(sat(.94*material.r+.55*material.g),3.);
 float ridge=pow(sat(.41*material.g+.9*material.b),4.);
 float density=exp(-max(0.,d)*2.13)*smoothstep(.018,.089,d);
 float hot=doppler*density*(.18+1.72*dust+.84*ridge+.48*bell((d-.128)/.038));
 vec3 color=mix(gold,pearl,sat(hot)) * hot;
 color+=gold*ridge*density*bell((d-.34)/.21)*.41;
 color+=arc*(.63+.78*doppler);
 color+=gold*.083*bell((cut-.03)/.39);
 // Sparse background sources are pulled into tangents outside the shadow.
 vec2 q=p*vec2(1.,.92);
 vec2 lens=q*(1.-.029/(dot(q,q)+.0001))*1020.+vec2(.77*time,0.);
 vec3 stars=caustics(lens+832.,40.)*2.05+caustics(lens+35.,21.)*.82;
 color+=smoothstep(.018,.142,cut)*stars*(1.-smoothstep(.15,.48,abs(uv.y-.5)));
 color+=pearl*(.67*bell((d-.49)/.005)+.33*bell((d-.664)/.004))*dust;
 color*=1.-smoothstep(.32,.49,abs(uv.y-.5));
 rendered=vec4(soften(color),1.);
}
