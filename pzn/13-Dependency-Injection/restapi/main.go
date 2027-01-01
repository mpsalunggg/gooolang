package main

import "13-Dependency-Injection/restapi/helper"

func main() {
	server := InitializedServer()

	err := server.ListenAndServe()
	helper.PanicIfError(err)
}
