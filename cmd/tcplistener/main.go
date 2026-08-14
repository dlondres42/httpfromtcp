package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
)

func getLinesChannel(con net.Conn) <-chan string {
	strChan := make(chan string)
	buffer := make([]byte, 8)
	var strToSplit []string
	lineToPrint := ""
	go func() {
		for {
			n, err := con.Read(buffer)
			if errors.Is(err, io.EOF) {
				break
			}
			strToSplit = strings.Split(string(buffer[:n]), "\n")
			if len(strToSplit) < 2 {
				lineToPrint += strToSplit[0]
			} else {
				for i := 0; i < len(strToSplit)-1; i++ {
					lineToPrint += strToSplit[i]
				}
				//fmt.Println(lineToPrint)
				strChan <- lineToPrint
				lineToPrint = strToSplit[len(strToSplit)-1]
			}
		}
		if len(lineToPrint) > 0 {
			strChan <- lineToPrint
		}
		close(strChan)
	}()
	return strChan
}

func main() {
	tcpListener, err := net.Listen("tcp", "127.0.0.1:42069")
	if err != nil {
		panic(err)
	}
	defer func() { _ = tcpListener.Close() }()

	for {
		con, err := tcpListener.Accept()
		if err != nil {
			fmt.Println("got", err)
			return
		}
		fmt.Println("Connection started!")
		linesChan := getLinesChannel(con)
		for line := range linesChan {
			fmt.Println(line)
		}

		_ = con.Close()
		fmt.Println("Channel and connection closing")
	}

}
