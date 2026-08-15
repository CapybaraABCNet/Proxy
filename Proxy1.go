package main

import (
  "sync"
  "encoding/binary"
  "strconv"
  "fmt"
  "io"
  "net"
)

func handleConnection(clientConn net.Conn) {
  fmt.Printf("[+] Новое подключение от %s\n", clientConn.RemoteAddr().String())
 
  found := false

  buf := make([]byte, 2)
  _, err := io.ReadFull(clientConn, buf)
  if err != nil {
    fmt.Println(err)
    return
  }

  version := buf[0]
  nmethods := buf[1]

  if version != 0x05 {
    clientConn.Close()
    return	
  }

  methods := make([]byte, nmethods)
  _, err = io.ReadFull(clientConn, methods)
  if err != nil {
    fmt.Println(err)
    return
  }
  
  for _, m := range methods {
    if m == 0x00 {
      found = true
      break
    }
  }

  if !found {
    clientConn.Close()
    return
  }

  clientConn.Write([]byte{0x05, 0x00})


  connect := make([]byte, 4)
  _, err = io.ReadFull(clientConn, connect)
  if err != nil {
    fmt.Println(err)
    return
  }
  
  var domain string
  var port uint16

  VER := connect[0]
  CMD := connect[1]
  RSV := connect[2]
  ATYP := connect[3]

  if VER != 0x05 { 
    clientConn.Close()
    return
  }
  
  if CMD != 0x01 {
    clientConn.Write([]byte{0x05, 0x07, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00})
    clientConn.Close()
    return
  }

  if RSV != 0x00 {
    clientConn.Close()
    return
  }
  
  if ATYP == 0x01 {
    IpN := make([]byte, 4)
    _, err = io.ReadFull(clientConn, IpN)
    if err != nil {
      fmt.Println(err)
      return
    }
    ip := net.IP(IpN)
    domain = ip.String()
    
    portBytes := make([]byte, 2)
    _, err = io.ReadFull(clientConn, portBytes)
    if err != nil {
      fmt.Println(err)
      return
  	  }
    port = binary.BigEndian.Uint16(portBytes)
  } else if ATYP == 0x04 {
    
    IpN := make([]byte, 16)
    _, err = io.ReadFull(clientConn, IpN)
    if err != nil {
      fmt.Println(err)
      return
    }

    ip := net.IP(IpN)
    domain = ip.String()
    
    portBytes := make([]byte, 2)
    _, err = io.ReadFull(clientConn, portBytes)
    if err != nil {
      fmt.Println(err)
      return
    }
    port = binary.BigEndian.Uint16(portBytes)

  } else if ATYP == 0x03 {
 
    L := make([]byte, 1)
    _, err = io.ReadFull(clientConn, L)
    if err != nil {
      fmt.Println(err)
      return
    }
    length := int(L[0])
    IpN := make([]byte, length)
    _, err = io.ReadFull(clientConn, IpN)
    if err != nil {
      fmt.Println(err)
      return
    }
    domain = string(IpN)
    
    portBytes := make([]byte, 2)
    _, err = io.ReadFull(clientConn, portBytes)
    if err != nil {
      fmt.Println(err)
      return
    }
    port = binary.BigEndian.Uint16(portBytes)
 
  }
  
  addres := net.JoinHostPort(domain, strconv.Itoa(int(port)))
  fmt.Printf("[+] Клиент хочет подключиться к %s:%d\n", domain, port)

  targetConn, err := net.Dial("tcp", addres)
  if err != nil {     
    fmt.Printf("[!] Ошибка подключения к %s: %v\n", addres, err)
    clientConn.Write([]byte{0x05, 0x01, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00})	
    clientConn.Close()
    return
  }

  fmt.Printf("[+] Успешно подключился к %s\n", addres)
  Ok := []byte{0x05, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
  clientConn.Write(Ok)

  var wg sync.WaitGroup
  wg.Add(2)

  go func() {
    defer wg.Done()
    _, err = io.Copy(targetConn, clientConn)
    if err != nil {
      fmt.Printf("[COPY] target->client error: %v\n", err)
    }
  }()
  
  go func() {
    defer wg.Done()
    _, err = io.Copy(clientConn, targetConn)
    if err != nil {
      fmt.Printf("[COPY] target->client error: %v\n", err)
    }
  }()

  fmt.Printf("[+] Мост запущен для %s:%d\n", domain, port)
  
  wg.Wait()

  clientConn.Close()
  targetConn.Close() 
}

func main() {
  listener, err := net.Listen("tcp", ":1080")
  if err != nil {
    fmt.Println(err)
    return
  }
 
  defer listener.Close()

  fmt.Println("[+] Работа началась")

  for {
    clientConn, err := listener.Accept()
    if err != nil {
      fmt.Println(err)
      return
    }

    go handleConnection(clientConn)
  }
}