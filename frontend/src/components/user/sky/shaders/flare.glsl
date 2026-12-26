vec3 spectrum(float x){
 vec3 v=max(vec3(.0),vec3(1.74*x,1.04*pow(max(x,0.),1.4),.45*x*x));
 return v;
}
const vec2 starPos=vec2(0.,394.);
const float sr=292.;
float loopAge(float onset){
 return panel>0?mod(wave-onset,5.):wave-onset;
}
float burstAt(float t){
 float charge=.5*smoothstep(.0,.41,t);
 float flash=smoothstep(.63,.81,t)*(.45+.38*bell((t-.9)/.28));
 return (charge+flash)*(1.-smoothstep(1.31,4.65,t))*(panel>0?1.:1.-smoothstep(3.93,4.83,wave));
}
// Longitude, onset, half span and apex height in the local solar frame.
vec4 activeRegion(int i){
 const vec4 region[7]=vec4[7](
  vec4(.045,.0,15.6,19.3),vec4(-.144,.43,13.8,10.6),vec4(.132,.29,8.3,8.9),
  vec4(-.237,.92,7.3,6.2),vec4(.249,1.19,9.4,7.1),
  vec4(0.,.55,9.7,8.7),vec4(0.,.12,7.4,6.3));
 vec4 site=region[i];
 if(panel>0){
   // Offsetting the active longitudes leaves smaller, quieter loops after a major release.
   const vec4 arc[7]=vec4[7](
     vec4(.195,0.,31.,32.),vec4(-.005,.78,17.,13.),vec4(.36,.07,11.,11.),
     vec4(-.15,2.61,14.,15.),vec4(.309,1.59,10.,17.),
     vec4(.128,2.63,21.,23.),vec4(.26,3.7,12.,14.));
   site=arc[i];
   if(panel==2){
     site.x-=.195;
     site.zw*=vec2(.93,.872);
   }
   return site;
 }
 float field=widthView()*sceneHeight();
 float scale=min(1.,field/222.);
 site.x=site.x*scale+(.474-focus)*field/sr;
 if(i==2)site.x+=.047*(1.-scale);
 if(i>=5)site.x=asin(clamp(((i==5?0.:1.)-focus)*field/sr,-.582,.623));
 site.zw*=mix(.72,1.,scale);
 return site;
}
float loopDirection(int i){return (i==0||i==4||i==5)?1.:-1.;}
float solarPan(){return .046*sin(.096*time)+.071*gaze.x;}
// Two rising currents deflect the same sightline for the limb and the loops.
vec2 heatHaze(vec2 q){
 float d=length(q)-sr;
 if(d>29.)return vec2(0.);
 vec2 ray=vec2(q.x,-d);
 vec3 eddy=textureLod(flecks,ray*vec2(.0042,.0048)+time*vec2(.024,.136),3.).rgb-.48;
 vec2 wisp=textureLod(flecks,ray*vec2(.013,.012)+.042*eddy.br+time*vec2(-.041,.184),2.).gb-.49;
 vec2 shift=vec2(7.3,5.32)*eddy.gr+vec2(2.3,1.55)*wisp;
 return shift*(1.-.47*bell(d/9.))*(1.-smoothstep(2.,29.,d));
}
// Orthonormal frame of a magnetic loop. Positive latitude faces the eye.
mat3 loopFrame(int i,float lon){
 const vec2 pose[7]=vec2[7](vec2(.112,.38),vec2(.488,-.72),vec2(-.058,-.39),
                           vec2(.112,.42),vec2(.333,.76),vec2(-.034,-.36),vec2(.044,-.6));
 float lat=pose[i].x;
 vec2 az=vec2(cos(lon),sin(lon));
 vec3 east=vec3(az,0.);
 vec3 normal=vec3(az.y,-az.x,0.)*cos(lat)+vec3(0.,0.,sin(lat));
 vec3 along=east*cos(pose[i].y)+cross(normal,east)*sin(pose[i].y);
 mat3 axes=mat3(along,normal,cross(normal,along));
 mat2 spin=turn(-solarPan());
 mat2 pitch=turn(-.071*gaze.y);
 for(int j=0;j<3;j++){
   axes[j].xz=spin*axes[j].xz;
   axes[j].yz=pitch*axes[j].yz;
 }
 return axes;
}
