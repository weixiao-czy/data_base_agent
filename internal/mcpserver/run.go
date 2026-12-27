// literature-mcp is a stateless stdio server. Only protocol traffic goes to stdout.
package mcpserver

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/weixiao-czy/data_base_agent/internal/planning"
	"github.com/weixiao-czy/data_base_agent/internal/search"
)

func Run(args []string) {
	flags := flag.NewFlagSet("LiteratureSearchAgent --mcp", flag.ExitOnError)
	model := flags.Bool("model", false, "enable the configured OPENAI_* gateway (may incur charges)")
	sci := flags.Bool("scimaster", false, "enable a locally installed scimaster-cli with SCIMASTER_API_KEY")
	flags.Parse(args)
	if flags.NArg() != 0 {
		log.Fatal("unexpected MCP argument")
	}
	var llm planning.Client
	var papers search.Client
	if *model {
		llm.APIKey, llm.BaseURL, llm.Model = os.Getenv("OPENAI_API_KEY"), os.Getenv("OPENAI_BASE_URL"), os.Getenv("OPENAI_MODEL")
		if llm.APIKey == "" {
			log.Fatal("--model requires OPENAI_API_KEY")
		}
	}
	if *sci {
		papers.SciMasterKey, papers.SciMasterURL = os.Getenv("SCIMASTER_API_KEY"), os.Getenv("SCIMASTER_BASE_URL")
		if papers.SciMasterKey == "" {
			log.Fatal("--scimaster requires SCIMASTER_API_KEY")
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := server(&llm, papers.Search, papers.Discover).Run(ctx, &mcp.StdioTransport{}); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}
