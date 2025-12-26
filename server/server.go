// package server

// import (
// 	"encoding/binary"
// 	"fmt"
// 	"io"
// 	"net"
// 	"os"
// )

// /*
// @info: creates a server to make tcp connections
//  **/
// func Server() {
// 	ln, err := net.Listen("tcp", ":8080")
// 	if err != nil {
// 		panic(err)
// 	}
// 	defer ln.Close() //defer: Schedules ln.Close() to run when the server() function exits (whether normally or via panic).
// 	// delays the code until the surrounding function executes
// 	fmt.Println("Server Listening on port :8080 ")
// 	for {
// 		conn, err := ln.Accept()
//         if err!=nil{
// 			 continue
// 		}
// 		go handle(conn)//goroutines
// 	}
// }
// func handle(conn net.Conn){
// 	defer conn.Close()
// 	fmt.Println("The incoming message is ....")
// 	buf:=make([]byte,1024)
// 		n ,err:=conn.Read(buf)//What this means:
// //Block until bytes arrive
// //tCP delivers raw bytes (no message boundaries)
// //You interpret the first bytes as the file name

// 		if err!=nil{
// 			return
// 		}
// 		fileName:=string(buf[:n])
// 		fmt.Println("Client requested :",fileName)

// 		//locally fetching file->
// 		file,err:=os.Open(fileName)
// 		if err!=nil{
// 			fmt.Println("File not found")
// 		    return
// 		}
// 		defer file.Close()
// 		info ,err:=file.Stat()
// 		if err!=nil{
// 			return
// 		}
// 		fileSize:=info.Size()

// 		err=binary.Write(conn,binary.BigEndian,fileSize)
// 		if err!=nil{
// 			return
// 		}

// 		_, err= io.Copy(conn,file)//copies the local file to the tcp connection 
// 		if err!=nil{
// 			fmt.Println("Error sending file:", err)
// 		return
// 		}
// 		fmt.Println("File sent successfully")
// 	}
package server

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"os"
)

func Server() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	defer ln.Close()

	fmt.Println("Server listening on :8080")

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go handle(conn)
	}
}

func handle(conn net.Conn) {
	defer conn.Close()

	// 1. Read filename length
	var nameLen uint32
	if err := binary.Read(conn, binary.BigEndian, &nameLen); err != nil {
		return
	}

	// 2. Read filename exactly
	nameBuf := make([]byte, nameLen)
	if _, err := io.ReadFull(conn, nameBuf); err != nil {
		return
	}
	filename := string(nameBuf)

	fmt.Println("Requested:", filename)

	// 3. Open file
	file, err := os.Open(filename)
	if err != nil {
		return
	}
	defer file.Close()

	// 4. Get file size
	info, err := file.Stat()
	if err != nil {
		return
	}
	fileSize := info.Size()

	// 5. Send file size
	if err := binary.Write(conn, binary.BigEndian, fileSize); err != nil {
		return
	}

	// 6. Stream file
	_, _ = io.Copy(conn, file)
}
