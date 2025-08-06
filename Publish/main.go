package publish

import (
	"log"

	"github.com/nats-io/nats.go"
)

func main(){
	cnn,err:=nats.Connect(nats.DefaultURL)
	if err!=nil{
		log.Fatalln("Error occured :",err)
	}
	defer cnn.Close()

	cnn.Publish("Hello",[]byte("Hiii"))
}