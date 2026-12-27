// Keep the standalone CLI available for existing source-based integrations.
package main

import (
	"github.com/weixiao-czy/data_base_agent/internal/mcpserver"
	"os"
)

func main() { mcpserver.Run(os.Args[1:]) }
