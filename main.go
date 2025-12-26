package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

const (
	readTimeout  = 30 * time.Second
	writeTimeout = 30 * time.Second
)

/*
Protocol:
Requester -> Peer
  [4 bytes] filename length (uint32)
  [N bytes] filename

Peer -> Requester
  [8 bytes] file size (int64)
  [file bytes]
*/

func main() {
	port := flag.String("port", "8080", "port to listen on")
	connect := flag.String("connect", "", "peer address to connect (ip:port)")
	file := flag.String("file", "", "file to request from peer")
	flag.Parse()

	// Every peer always listens
	go startListener(*port)

	// Optional: act as requester
	if *connect != "" && *file != "" {
		go requestFile(*connect, *file)
	}

	// Keep peer alive
	select {}
}

func startListener(port string) {
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		panic(err)
	}
	fmt.Println("Listening on port", port)

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go handleIncoming(conn)
	}
}

func handleIncoming(conn net.Conn) {
	defer conn.Close()

	// Protect server from slow or dead peers
	_ = conn.SetReadDeadline(time.Now().Add(readTimeout))
	_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))

	// 1. Read filename length
	var nameLen uint32
	if err := binary.Read(conn, binary.BigEndian, &nameLen); err != nil {
		fmt.Println("Failed to read filename length:", err)
		return
	}

	// 2. Read filename
	nameBuf := make([]byte, nameLen)
	if _, err := io.ReadFull(conn, nameBuf); err != nil {
		fmt.Println("Failed to read filename:", err)
		return
	}
	filename := string(nameBuf)

	fmt.Println("Incoming request for:", filename)

	// 3. Open file
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("File not found:", filename)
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
		fmt.Println("Failed to send file size:", err)
		return
	}

	// 6. Stream file -> socket
	_, err = io.Copy(conn, file)
	if err != nil {
		fmt.Println("Error streaming file:", err)
		return
	}

	fmt.Println("Completed transfer:", filename)
}

func requestFile(addr, filename string) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	_ = conn.SetReadDeadline(time.Now().Add(readTimeout))
	_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))

	// 1. Send filename length
	if err := binary.Write(conn, binary.BigEndian, uint32(len(filename))); err != nil {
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
	_, err = io.CopyN(out, conn, fileSize)
	if err != nil {
		panic(err)
	}

	fmt.Println("Received file:", filename)
}
	