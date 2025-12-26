// package client

// import (
// 	"encoding/binary"
// 	"io"
// 	"net"
// 	"os"
// )
// func Client (){
// 	ln,err:=net.Dial("tcp","localhost:8080")
// 	if err!=nil{
// 		panic(err)
// 	}
// 	defer ln.Close()
// 	fileName:="new.docx"
// 	ln.Write([]byte(fileName))

// 	var fileSize int64
// 	err=binary.Read(ln,binary.BigEndian,&fileSize)
// 	if err!=nil{
// 		panic(err)
// 	}

// 	out,err:=os.Create("recieved_"+fileName)
// 	if err!=nil{
// 		panic(err)
// 	}
//     defer out.Close()

// 	_, err=io.CopyN(out,ln,fileSize)
// 	if err!=nil{
// 		panic(err)
// 	}
// }
package client

import (
	"encoding/binary"
	"io"
	"net"
	"os"
)

func Client() {
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	filename := "new.docx"

	// 1. Send filename length
	nameLen := uint32(len(filename))
	if err := binary.Write(conn, binary.BigEndian, nameLen); err != nil {
		panic(err)
	}

	// 2. Send filename
	if _, err := conn.Write([]byte(filename)); err != nil {
		panic(err)
	}

	// 3. Read file size
	var fileSize int64
	if err := binary.Read(conn, binary.BigEndian, &fileSize); err != nil {
		panic(err)
	}

	// 4. Create output file
	out, err := os.Create("received_" + filename)
	if err != nil {
		panic(err)
	}
	defer out.Close()

	// 5. Read exactly fileSize bytes
	if _, err := io.CopyN(out, conn, fileSize); err != nil {
		panic(err)
	}
}
