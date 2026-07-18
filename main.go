package main

import (
	"fmt"
	"io"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":9000")
	con_clients := 0
	if err != nil {
		fmt.Println("Error starting TCP server", err)
		return
	}

	defer listener.Close()
	fmt.Println("TCP Echo Server started on port 9000...")

	for {
		conn, err := listener.Accept()
		con_clients++
		if err != nil {
			panic(err)
		}

		fmt.Println("client connected with address", conn.RemoteAddr(), "conncurrent clients", con_clients)

		for {
			cmd, err := readCommand(conn)
			if err != nil {
				conn.Close()
				con_clients--
				fmt.Println("client disconnected", conn.RemoteAddr(), "concurrent clients", con_clients)

				if err == io.EOF {
					break
				}
				fmt.Println("err", err)
			}
			fmt.Println("command", cmd)
			if err = respond(cmd, conn); err != nil {
				fmt.Println("err write:", err)
			}
		}
	}
}

func readCommand(c net.Conn) (string, error) {
	var buf []byte = make([]byte, 512)
	n, err := c.Read(buf[:])
	if err != nil {
		return "", err
	}

	return string(buf[:n]), nil
}

func respond(cmd string, c net.Conn) error {
	if _, err := c.Write([]byte(cmd)); err != nil {
		return err
	}
	return nil
}
