// Package maxprofit
package maxprofit

import (
	"fmt"
	"math"
)

func Solution(A []int) int {
	buy := math.MaxInt
	sell := 0
	profit := 0
	for _, v := range A {
		if v < buy {
			buy = v
			sell = 0
		} else if v > sell {
			sell = v
			newProfit := sell - buy
			if newProfit > profit {
				profit = newProfit
			}
		}
	}
	fmt.Printf("sell: %v | buy: %v\n", sell, buy)

	return profit
}
