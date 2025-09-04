package components

import (
	"fmt"

	"github.com/guptarohit/asciigraph"
)

func CreateGraph(width int, height int, prices []float64, last float64) string {
	graph := asciigraph.Plot(prices,
		asciigraph.Width(width),
		asciigraph.Height(height),
		asciigraph.Caption(fmt.Sprintf("BTC/USDT %.2f", last)),
	)

	return graph
}
