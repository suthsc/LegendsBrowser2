package server

import (
	"fmt"
	"os"

	"github.com/robertjanetzko/LegendsBrowser2/backend2/index"
)

func (srv *DfServer) buildIndex(file string) {
	fi, err := os.Stat(file)
	if err != nil {
		fmt.Println("index error:", err)
		srv.ctx.isLoading = false
		return
	}
	total := fi.Size()
	srv.ctx.progress = loadProgress{Message: "Scanning " + file, Total: total}

	idx, err := index.BuildIndex(file, func(pos int64) {
		srv.ctx.progress.Pos = pos
	})
	if err != nil {
		fmt.Println("index error:", err)
		srv.ctx.isLoading = false
		return
	}

	srv.ctx.idx = idx
	srv.ctx.isLoading = false
	fmt.Printf("Index complete: %d HFs, %d sites, %d entities, %d events\n",
		len(idx.Hf), len(idx.Site), len(idx.Entity), len(idx.Events))
}
