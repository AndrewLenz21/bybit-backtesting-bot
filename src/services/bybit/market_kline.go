package bybit_service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

// ====================================
// Kline Fetching and Parsing
// ====================================
// obtainBybitCandlesResponse fetches candles in paginated chunks.
func (c *SymbolInterval) obtainBybitCandlesResponse(interval string) (*BybitKlineResponse, error) {
	const maxLimit = 1000 // Bybit API per-request limit.

	var combinedResult BybitKlineResponse
	combinedResult.Category = "linear"
	combinedResult.Symbol = c.Symbol

	currentStart := c.StartDateTimestamp
	for currentStart < c.EndDateTimestamp {
		// Compute time range for current chunk.
		currentEnd := currentStart + maxLimit*intervalToMilliseconds(interval)
		if currentEnd > c.EndDateTimestamp {
			currentEnd = c.EndDateTimestamp
		}
		// Request params for current chunk.
		params := map[string]interface{}{
			"category": "linear",
			"symbol":   c.Symbol,
			"interval": interval,
			"start":    currentStart,
			"end":      currentEnd,
			"limit":    maxLimit,
		}

		// Request chunk from Bybit API.
		serverKlineResult, err := Client.NewUtaBybitServiceWithParams(params).GetMarketKline(context.Background())
		if err != nil {
			return nil, fmt.Errorf("error fetching Bybit kline data: %w", err)
		}

		// Marshal generic Result payload.
		resultKlineJSON, err := json.Marshal(serverKlineResult.Result)
		if err != nil {
			return nil, fmt.Errorf("error marshalling Bybit kline result: %w", err)
		}

		// Unmarshal chunk payload into response model.
		var bybitKlineResult BybitKlineResponse
		if err := json.Unmarshal(resultKlineJSON, &bybitKlineResult); err != nil {
			return nil, fmt.Errorf("error parsing Bybit kline payload: %w", err)
		}

		// Append chunk to accumulated list.
		combinedResult.List = append(combinedResult.List, bybitKlineResult.List...)

		// Move window start to current chunk end.
		currentStart = currentEnd
	}

	return &combinedResult, nil
}

func obtainCandlesResult(bybitResult *BybitKlineResponse) (*CandlesResult, error) {
	// Convert Bybit raw list ([][7]string-like) into typed Candle models.
	candles := make([]Candle, 0, len(bybitResult.List))

	for _, item := range bybitResult.List {
		//fmt.Print(len(item))
		if len(item) != 7 {
			fmt.Printf("Unespected format from candles list: %v\n", item)
			continue
		}

		// Parse each kline item.
		startTime, err := strconv.ParseInt(item[0], 10, 64)
		if err != nil {
			fmt.Printf("Error parsing startTime: %v\n", err)
			continue
		}
		openPrice, err := strconv.ParseFloat(item[1], 64)
		if err != nil {
			fmt.Printf("Error parsing openPrice: %v\n", err)
			continue
		}
		highPrice, err := strconv.ParseFloat(item[2], 64)
		if err != nil {
			fmt.Printf("Error parsing highPrice: %v\n", err)
			continue
		}
		lowPrice, err := strconv.ParseFloat(item[3], 64)
		if err != nil {
			fmt.Printf("Error parsing lowPrice: %v\n", err)
			continue
		}
		closePrice, err := strconv.ParseFloat(item[4], 64)
		if err != nil {
			fmt.Printf("Error parsing closePrice: %v\n", err)
			continue
		}
		volume, err := strconv.ParseFloat(item[5], 64)
		if err != nil {
			fmt.Printf("Error parsing volume: %v\n", err)
			continue
		}
		turnover, err := strconv.ParseFloat(item[6], 64)
		if err != nil {
			fmt.Printf("Error parsing turnover: %v\n", err)
			continue
		}

		// Build typed candle.
		candle := Candle{
			StartTime:  startTime,
			OpenPrice:  openPrice,
			HighPrice:  highPrice,
			LowPrice:   lowPrice,
			ClosePrice: closePrice,
			Volume:     volume,
			Turnover:   turnover,
		}
		candles = append(candles, candle)
	}

	// Fetch instrument metadata used by sizing and reporting.
	coinInfo, err := obtainCoinInfo(bybitResult.Symbol)
	if err != nil {
		return nil, fmt.Errorf("error on obtainCoinInfo: %w", err)
	}

	// Build final typed result.
	candlesResult := CandlesResult{
		Category: bybitResult.Category,
		Symbol:   bybitResult.Symbol,
		List:     candles,
		CoinInfo: coinInfo,
	}

	return &candlesResult, nil
}

func obtainCoinInfo(coin string) (*CoinInfo, error) {
	params := map[string]interface{}{"category": "linear", "symbol": coin}
	service, err := Client.NewUtaBybitServiceWithParams(params).GetInstrumentInfo(context.Background())
	if err != nil {
		return nil, fmt.Errorf("error fetching instrument info: %w", err)
	}
	// Marshal service result into map for field extraction.
	resultJSON, err := json.Marshal(service.Result)
	if err != nil {
		return nil, fmt.Errorf("error marshalling instrument info result: %w", err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(resultJSON, &result); err != nil {
		return nil, fmt.Errorf("error parsing instrument info map: %w", err)
	}
	list, ok := result["list"].([]interface{})
	if !ok || len(list) == 0 {
		return nil, fmt.Errorf("instrument list is empty")
	}
	firstItem, ok := list[0].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid first instrument entry type")
	}

	// Parse launch time.
	launchTimeStr, _ := firstItem["launchTime"].(string)
	launchTime, err := strconv.ParseInt(launchTimeStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("error parsing launchTime: %w", err)
	}
	launchTimeFormatted := time.UnixMilli(launchTime).UTC().Format("02/01/2006 15:04:05")

	// Parse price scale.
	tickerStr, _ := firstItem["priceScale"].(string)
	ticker, err := strconv.ParseFloat(tickerStr, 64)
	if err != nil {
		return nil, fmt.Errorf("error parsing priceScale: %w", err)
	}

	// Parse lot size filters.
	lotSizeFilter, ok := firstItem["lotSizeFilter"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("lotSizeFilter not found")
	}

	minAmountStr, _ := lotSizeFilter["minOrderQty"].(string)
	minAmount, err := strconv.ParseFloat(minAmountStr, 64)
	if err != nil {
		return nil, fmt.Errorf("error parsing minOrderQty: %w", err)
	}

	maxAmountStr, _ := lotSizeFilter["maxOrderQty"].(string)
	maxAmount, err := strconv.ParseFloat(maxAmountStr, 64)
	if err != nil {
		return nil, fmt.Errorf("error parsing maxOrderQty: %w", err)
	}

	// Build metadata object.
	return &CoinInfo{
		LaunchTime:          launchTime,
		LaunchTimeFormatted: launchTimeFormatted,
		Ticker:              ticker,
		MinAmount:           minAmount,
		MaxAmount:           maxAmount,
	}, nil
}
