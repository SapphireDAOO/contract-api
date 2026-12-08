package wallet

import (
	"context"
	"log/slog"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"github.com/SapphireDAOO/contract-api/internal/config"
	"github.com/SapphireDAOO/contract-api/internal/discord"
	"github.com/SapphireDAOO/contract-api/internal/units"
)

const (
	minBalanceWei   = 5_000_000_000_000_000
	nativeDecimals  = 18
	balanceDecimals = 5
	checkInterval   = time.Minute
)

var minBalance = big.NewInt(minBalanceWei)

type balanceReader interface {
	BalanceAt(ctx context.Context, account common.Address, blockNumber *big.Int) (*big.Int, error)
}

type alerter interface {
	SendEmbed(embed discord.Embed)
}

type wallet struct {
	name    string
	address common.Address
}

type Monitor struct {
	reader      balanceReader
	alerts      alerter
	explorerURL string
	wallets     []wallet
}

func NewMonitor(reader balanceReader, alerts alerter, explorerURL string, clef config.Clef) *Monitor {
	wallets := make([]wallet, 0, 3)
	index := make(map[common.Address]int)
	for _, account := range []struct {
		name string
		raw  string
	}{
		{"Intermediate relayer", clef.IntermediateRelayer},
		{"Notes relayer", clef.NotesRelayer},
		{"Automator", clef.Automator},
	} {
		if !common.IsHexAddress(account.raw) {
			continue
		}
		address := common.HexToAddress(account.raw)
		if address == (common.Address{}) {
			continue
		}
		if i, ok := index[address]; ok {
			wallets[i].name += ", " + account.name
			continue
		}
		index[address] = len(wallets)
		wallets = append(wallets, wallet{name: account.name, address: address})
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
	for _, w := range m.wallets {
		balance, err := m.reader.BalanceAt(ctx, w.address, nil)
		if err != nil {
			slog.Warn("wallet balance check failed", "name", w.name, "wallet", w.address.Hex(), "error", err)
			continue
		}
		if balance.Cmp(minBalance) >= 0 {
			continue
		}

		formatted := formatBalance(balance)
		minimum := formatBalance(minBalance)
		slog.Error("wallet balance below minimum",
			"name", w.name, "wallet", w.address.Hex(), "balance", formatted, "minimum", minimum)
		m.alerts.SendEmbed(discord.Embed{
			Title: "Low wallet balance: " + w.name,
			Color: discord.ColorRed,
			Fields: []discord.Field{
				{Name: "Name", Value: w.name},
				{Name: "Wallet", Value: discord.AddressLink(m.explorerURL, w.address)},
				{Name: "Balance", Value: formatted, Inline: true},
				{Name: "Minimum", Value: minimum, Inline: true},
			},
		})
	}
}

func formatBalance(wei *big.Int) string {
	formatted := units.Format(wei, nativeDecimals)
	whole, fraction, _ := strings.Cut(formatted, ".")
	return whole + "." + fraction[:balanceDecimals]
}
