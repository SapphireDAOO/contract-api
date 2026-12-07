package wallet

import (
	"context"
	"log/slog"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"github.com/SapphireDAOO/contract-api/internal/config"
	"github.com/SapphireDAOO/contract-api/internal/discord"
	"github.com/SapphireDAOO/contract-api/internal/units"
)

const (
	minBalanceWei  = 5_000_000_000_000_000
	nativeDecimals = 18
	checkInterval  = time.Minute
)

var minBalance = big.NewInt(minBalanceWei)

type balanceReader interface {
	BalanceAt(ctx context.Context, account common.Address, blockNumber *big.Int) (*big.Int, error)
}

type alerter interface {
	SendEmbed(embed discord.Embed)
}

type Monitor struct {
	reader      balanceReader
	alerts      alerter
	explorerURL string
	wallets     []common.Address
}

func NewMonitor(reader balanceReader, alerts alerter, explorerURL string, clef config.Clef) *Monitor {
	wallets := make([]common.Address, 0, 3)
	seen := make(map[common.Address]bool)
	for _, raw := range []string{clef.IntermediateRelayer, clef.NotesRelayer, clef.Automator} {
		if !common.IsHexAddress(raw) {
			continue
		}
		address := common.HexToAddress(raw)
		if address == (common.Address{}) || seen[address] {
			continue
		}
		seen[address] = true
		wallets = append(wallets, address)
	}
	return &Monitor{reader: reader, alerts: alerts, explorerURL: explorerURL, wallets: wallets}
}

func (m *Monitor) Run(ctx context.Context) {
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	for {
		m.check(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (m *Monitor) check(ctx context.Context) {
	for _, wallet := range m.wallets {
		balance, err := m.reader.BalanceAt(ctx, wallet, nil)
		if err != nil {
			slog.Warn("wallet balance check failed", "wallet", wallet.Hex(), "error", err)
			continue
		}
		if balance.Cmp(minBalance) >= 0 {
			continue
		}

		formatted := units.Format(balance, nativeDecimals)
		minimum := units.Format(minBalance, nativeDecimals)
		slog.Error("wallet balance below minimum", "wallet", wallet.Hex(), "balance", formatted, "minimum", minimum)
		m.alerts.SendEmbed(discord.Embed{
			Title: "Low wallet balance",
			Color: discord.ColorRed,
			Fields: []discord.Field{
				{Name: "Wallet", Value: discord.AddressLink(m.explorerURL, wallet)},
				{Name: "Balance", Value: formatted, Inline: true},
				{Name: "Minimum", Value: minimum, Inline: true},
			},
		})
	}
}
