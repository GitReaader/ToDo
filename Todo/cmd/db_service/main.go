package main

import (
	"Study/Todo/internal/dbservice"
	"context"
	"fmt"

	"github.com/joho/godotenv"
)

func main() {

	dbctx, dbctxCancel := context.WithCancel(context.Background())
	defer dbctxCancel()

	err := godotenv.Load()
	if err != nil {
		fmt.Println("Env load err:", err)
		return
	}

	pool, err := dbservice.CreatePool(dbctx)
	if err != nil {
		fmt.Println("Failed create pool:", err)
		return
	}
	defer pool.Close()

}
