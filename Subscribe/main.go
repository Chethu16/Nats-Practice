package subscribe

import (
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

func main(){
	cnn,err:=nats.Connect(nats.DefaultURL)
	if err!=nil{
		log.Fatalln("Error occured :",err)
	}
	defer cnn.Close()
	cnn.Subscribe("Hello",func(msg *nats.Msg){
		fmt.Printf("I got msg:%s\n",string(msg.Data))
	})
	time.Sleep(1 *time.Hour)
}