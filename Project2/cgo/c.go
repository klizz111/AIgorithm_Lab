package main

/*
#include <stdio.h>
int SayHello() {
 puts("Hello World");
    return 0;
}

int add(int a, int b) {
	return a + b;
}
*/
import "C"
import (
	"fmt"
)

func main() {
	ret := C.SayHello()
	fmt.Println(ret)
	fmt.Println(C.add(1, 2))
}
