uniform float dayMix;
float flyby(float t){return exp(-sq((t-1.53)/1.31))*smoothstep(0.,.57,t);}
// View from an outer arm. The same camera basis projects the stars and
// traces the ray through the emitting layers, from the far side to the eye.
float bank(){return panel==2?-1.205:panel==1?-.218:-.193-.049*lowWindow()+.039*gaze.y;}
float focalG(){return panel==2?.503:panel==1?1.68:mix(1.083,.596,lowWindow());}
// In screen coordinates the arms wind clockwise outward, trailing the rotation.
float phaseG(){return .438+(panel>0?.033:.009)*time+sweep-.092*gaze.x;}
float pitchG(){return (panel==2?.625:panel==1?.322:.316)+.077*gaze.y+.009*sin(.13*time);}
float crossingG(){return flyby(wave)*(1.-smoothstep(2.25,3.58,wave));}
float cameraG(){return (panel==1?1.53:panel==2?2.03:1.098)-.054*crossingG();}
vec2 nucleus(){
 if(panel==2)return vec2(focus,viewY);
 return (panel>0?vec2(focus,viewY):vec2(mix(.538,.504,lowWindow()),mix(.383,.382,lowWindow())))+
   gaze*vec2(.017,.012)+.004*vec2(sin(.15*time),sin(.17*time+.43));
}
vec2 starlight(vec3 sensor){
 return nucleus()+turn(bank())*sensor.xy*focalG()/(sensor.z*vec2(widthView(),1.));
}
float winding(float r){
 return (panel==1?5.47:panel==2?3.37:2.69)*log(1.+7.7*r);
}
float spiralPhase(vec2 gal,float r){
 return atan(gal.y,gal.x)-winding(r);
}
float warpG(vec2 gal,float angle,float r){
 return (.034*gal.x-.029*gal.y)*smoothstep(.24,.87,r)+
        smoothstep(.051,.229,r)*(.0117*sin(2.*angle+.73)+.009*cos(4.*gal.x+gal.y));
}
