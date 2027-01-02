package main

import "13-Dependency-Injection/restapi/helper"

func main() {
	server, cleanup, err := InitializedServer()
	helper.PanicIfError(err)
	defer cleanup()

	err = server.ListenAndServe()
	helper.PanicIfError(err)
}
