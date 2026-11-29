package main
import (
	"fmt"
	"net"
	"os"
	"io"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:9000")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer conn.Close()

	done := make(chan struct{}, 2)

	//горутина чтения из соединения
	go func() {
		io.Copy(os.Stdout, conn)
		done <-struct{}{}
	}()

	//запись в канал
	go func() {
		io.Copy(conn, os.Stdin)
		done <-struct{}{}
	}()

	<-done
}
