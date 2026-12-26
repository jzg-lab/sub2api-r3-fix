// Sparse sources use the same bent ray as the background, including the secondary image.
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
float discTilt(){
 float tilt=panel==2?-.156:panel==1?-.067:-.122/max(2.23,widthView());
 return tilt+.006*pivot.x;
}
float lensSize(){
 if(panel==2)return .635;
 return panel==1?widthView()*.238:max(.72,widthView()*.419);
}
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
