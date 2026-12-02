// Command openapi writes the OpenAPI document of the API to a file.
package main

import (
	"fmt"
	"os"

	"github.com/gin-gonic/gin"

	"github.com/neovenise/neocollects-api/internal/app"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	path := "openapi.yaml"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	// Describe every route and write the document.
	if err := app.WriteOpenAPI(path); err != nil {
		fmt.Fprintln(os.Stderr, "openapi:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", path)
}
