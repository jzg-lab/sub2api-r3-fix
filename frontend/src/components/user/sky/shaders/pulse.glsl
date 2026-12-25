const float recoilDelay=.245; // First recoil of the camera mount, in seconds.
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
