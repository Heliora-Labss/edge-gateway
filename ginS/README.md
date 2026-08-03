# Gin Default Server

This is API experiment for Gin.

```go
package main

import (
	"github.com/Heliora-Labss/edge-gateway"
	"github.com/Heliora-Labss/edge-gateway/ginS"
)

func main() {
	ginS.GET("/", func(c *gin.Context) { c.String(200, "Hello World") })
	ginS.Run()
}
```
