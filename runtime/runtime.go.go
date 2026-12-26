package runtime

var StartChannel = make(chan struct{})

func WaitForStart(){
	<- StartChannel 
}