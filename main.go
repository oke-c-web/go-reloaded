package main

import (
	"fmt"
	"strconv"
)

func hexToDex(hexStr string) (int64, error) {

	return strconv.ParseInt(hexStr, 16, 64)

}

func binToDex(binStr string) (int64, error) {

	return strconv.ParseInt(binStr, 2, 64)

}

func main() {
	fmt.Println(binToDex("10"))
	fmt.Println(hexToDex("1E"))
}
