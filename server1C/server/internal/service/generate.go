package service

import (
	"fmt"
	"math/rand"
	"net"
	"sync"
)

var letterRunes = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")

func GenerateNameImg() string {
	res := make([]rune, 10)

	mu := sync.Mutex{}

	mu.Lock()
	defer mu.Unlock()

	for i := range res {
		res[i] = letterRunes[rand.Intn(len(letterRunes))]
	}

	return string(res)
}

func GetLocalIPs() []string {
	var ips []string
	ips = append(ips, "http://localhost:3000", "http://localhost", "http://127.0.0.1", "http://localhost:80")

	addrs, _ := net.InterfaceAddrs()
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				ips = append(ips, fmt.Sprintf("http://%s:80", ipnet.IP.String()))
			}
		}
	}
	return ips
}
