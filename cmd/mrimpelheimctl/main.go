package main

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/mrimsu/mrimpelheim/internal/account"
	"github.com/mrimsu/mrimpelheim/internal/config"
	"github.com/mrimsu/mrimpelheim/internal/database"
)

const (
	defaultConfigPath = "/usr/local/etc/mrimpelheim/config.toml"
	passwordCharset   = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	passwordLength    = 8
	usageText         = `usage: mrimpelheimctl account --login LOGIN [--config PATH]`
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}

	switch os.Args[1] {
	case "account":
		if err := runAccount(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "failed to create account: %v\n", err)
			os.Exit(1)
		}
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, usageText)
	os.Exit(2)
}

func runAccount(args []string) error {
	flags := flag.NewFlagSet("account", flag.ContinueOnError)

	configPath := flags.String("config", defaultConfigPath, "path to config file")
	loginFlag := flags.String("login", "", "account login (ex. nagibator2k7@mail.ru)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	login := strings.TrimSpace(*loginFlag)
	if login == "" {
		return fmt.Errorf("login is required")
	}

	password, err := secureRandomString(passwordCharset, passwordLength)
	if err != nil {
		return fmt.Errorf("failed to generate password: %w", err)
	}
	passwordHash := md5.Sum([]byte(password))

	cfg, err := config.ReadConfig(*configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("failed to connect database: %w", err)
	}
	defer db.Close()

	accounts := account.NewStore(db)
	acc, err := accounts.Create(ctx, account.AccountDTO{
		Login:    login,
		Password: hex.EncodeToString(passwordHash[:]),
	})
	if err != nil {
		return fmt.Errorf("failed to create account: %w", err)
	}

	fmt.Printf(
		"Account created: id=%d, login=%s, password=%s\n",
		acc.ID, acc.Login, password,
	)
	return nil
}

func secureRandomString(charset string, length int) (string, error) {
	max := big.NewInt(int64(len(charset)))
	result := make([]byte, length)
	for i := range result {
		num, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		result[i] = charset[num.Int64()]
	}
	return string(result), nil
}
