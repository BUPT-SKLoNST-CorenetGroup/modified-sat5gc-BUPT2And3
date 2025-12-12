package main

import (
	"fmt"
	"os"
)

func main() {
	cwd, err := os.Getwd() // 获取当前工作目录
	if err != nil {
		fmt.Println("Error getting current working directory:",err)
		return
	}
	fmt.Println("Current working directory:",cwd)
}