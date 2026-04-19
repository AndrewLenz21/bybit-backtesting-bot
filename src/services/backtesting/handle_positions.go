package backtesting

import (
	bybit_service "cripty-bot/src/services/bybit"
	"fmt"
	"math"
	"time"
)

// ====================================
// Position Creation
// ====================================
// createPosition builds a pending position with precomputed risk metrics.
func createPosition(positionType string, entryPrice, stopLoss, takeProfit float64, candleIndex int, startTimestamp int64, current_capital float64, position_value float64, minQtyPosition float64, maker float64, positionNumber int) *Position {

	contracts, totalCost, err := bybit_service.CalculateContracts(
		entryPrice,
		current_capital,
		position_value,
		minQtyPosition,
		maker, // Maker Fee
	)
	if err != nil {
		fmt.Printf("Error calculating contracts: %v\n", err)
		return nil
	}

	// Compute stop-loss/take-profit distances in percentage terms.
	slPerc := math.Abs((stopLoss - entryPrice) / entryPrice * 100)
	tpPerc := math.Abs((takeProfit - entryPrice) / entryPrice * 100)

	// Compute risk-reward ratio.
	riskReward := 0.0
	if slPerc > 0 {
		riskReward = tpPerc / slPerc
	}

	position := &Position{
		PositionNumber: positionNumber,
		Type:           PositionType(positionType),
		Price: PriceInfo{
			EntryPrice:      entryPrice,
			StopLoss:        stopLoss,
			TakeProfit:      takeProfit,
			SLPercentage:    slPerc,
			TPPercentage:    tpPerc,
			RiskRewardRatio: riskReward,
		},
		Value:       totalCost,
		Contracts:   contracts,
		OrderStatus: OrderPending,
		Time: TimeInfo{
			CandleIndexStart:  candleIndex,
			StartTimestamp:    startTimestamp,
			EndTimestamp:      0,
			ReadableStartTime: time.UnixMilli(startTimestamp).UTC().Format("2006-01-02 15:04:05"),
			ReadableEndTime:   "",
		},
		AccountMetrics: AccountMetrics{
			AccountValue: current_capital,
			Profit:       0.0,
		},
		LimitOrder: true,
	}

	return position
}

// ====================================
// Open Position Lifecycle
// ====================================
// handleOpenPosition checks TP/SL hit conditions and closes a position if needed.
func handleOpenPosition(currCandle bybit_service.Candle, position *Position, positions *[]*Position, finalCapital *float64, taker float64, index int) (bool, int, *Position) {
	lastClosedIndex := -1
	positionOpen := true

	switch position.Type {
	case PositionLong:
		if currCandle.HighPrice >= position.Price.TakeProfit {
			// Long take-profit hit.
			profit := (position.Price.TakeProfit - position.Price.EntryPrice) * position.Contracts
			profit -= profit * taker / 100
			position.AccountMetrics.Profit = profit
			*finalCapital += profit
			position.AccountMetrics.AccountValue = *finalCapital

			position.Time.EndTimestamp = currCandle.StartTime
			position.Time.ReadableEndTime = time.UnixMilli(position.Time.EndTimestamp).UTC().Format("2006-01-02 15:04:05")

			position.Time.CandleIndexEnd = index
			*positions = append(*positions, position)

			positionOpen = false
			lastClosedIndex = index
		} else if currCandle.LowPrice <= position.Price.StopLoss {
			// Long stop-loss hit.
			loss := (position.Price.EntryPrice - position.Price.StopLoss) * position.Contracts
			loss -= loss * taker / 100
			position.AccountMetrics.Profit = -loss
			*finalCapital -= loss
			position.AccountMetrics.AccountValue = *finalCapital

			position.Time.EndTimestamp = currCandle.StartTime
			position.Time.ReadableEndTime = time.UnixMilli(position.Time.EndTimestamp).UTC().Format("2006-01-02 15:04:05")

			position.Time.CandleIndexEnd = index
			*positions = append(*positions, position)

			positionOpen = false
			lastClosedIndex = index
		}
	case PositionShort:
		if currCandle.LowPrice <= position.Price.TakeProfit {
			// Short take-profit hit.
			profit := (position.Price.EntryPrice - position.Price.TakeProfit) * position.Contracts
			profit -= profit * taker / 100
			position.AccountMetrics.Profit = profit
			*finalCapital += profit
			position.AccountMetrics.AccountValue = *finalCapital

			position.Time.EndTimestamp = currCandle.StartTime
			position.Time.ReadableEndTime = time.UnixMilli(position.Time.EndTimestamp).UTC().Format("2006-01-02 15:04:05")

			position.Time.CandleIndexEnd = index
			*positions = append(*positions, position)

			positionOpen = false
			lastClosedIndex = index
		} else if currCandle.HighPrice >= position.Price.StopLoss {
			// Short stop-loss hit.
			loss := (position.Price.StopLoss - position.Price.EntryPrice) * position.Contracts
			loss -= loss * taker / 100
			position.AccountMetrics.Profit = -loss
			*finalCapital -= loss
			position.AccountMetrics.AccountValue = *finalCapital

			position.Time.EndTimestamp = currCandle.StartTime
			position.Time.ReadableEndTime = time.UnixMilli(position.Time.EndTimestamp).UTC().Format("2006-01-02 15:04:05")

			position.Time.CandleIndexEnd = index
			*positions = append(*positions, position)

			positionOpen = false
			lastClosedIndex = index
		}
	default:
		fmt.Println("[DEBUG] Unknown Position Type")
	}

	return positionOpen, lastClosedIndex, position
}

// ====================================
// Capital Management
// ====================================
// updateMonthlyInterest applies a fixed monthly contribution when month changes.
func (b *BacktestParams) updateMonthlyInterest(currTime int64, final_capital, total_invest float64, lastMonth time.Month) (float64, float64, time.Month) {
	currentMonth := time.UnixMilli(currTime).UTC().Month()
	if currentMonth != lastMonth {
		final_capital += b.CompInterest
		total_invest += b.CompInterest
		lastMonth = currentMonth
	}
	return final_capital, total_invest, lastMonth
}
