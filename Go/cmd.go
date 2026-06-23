package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

type cliConfig struct {
	address      string
	port         string
	username     string
	internal     bool
	hashFile     string
	singleHash   string
	filesToHash  []string
	categoryName string
}

var cfg cliConfig

var rootCmd = &cobra.Command{
	Use:          "ksc_app_category_from_hashlist",
	Short:        "Наполнение категории приложений KSC SHA-256 хешами",
	Long:         "Импорт SHA-256 хешей в категорию приложений Kaspersky Security Center через REST API",
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if cfg.hashFile == "" && cfg.singleHash == "" && len(cfg.filesToHash) == 0 {
			return fmt.Errorf("укажите --hash-file, --hash или --file-to-hash")
		}
		return runApp(cfg)
	},
}

func init() {
	rootCmd.PersistentFlags().BoolP("help", "h", false, "Показать справку и выйти")

	flags := rootCmd.Flags()

	flags.StringVar(&cfg.address, "address", "127.0.0.1", "Адрес KSC сервера")
	flags.StringVar(&cfg.port, "port", "13299", "Порт API на KSC")
	flags.StringVar(&cfg.username, "username", "", "Логин для аутентификации на KSC")
	flags.BoolVar(&cfg.internal, "internal", false, "Производить аутентификацию на KSC API как внутренний пользователь KSC")
	flags.StringVar(&cfg.hashFile, "hash-file", "", "Файл с хешами SHA-256 (каждый хеш на отдельной строке)")
	flags.StringVar(&cfg.singleHash, "hash", "", "Одиночный SHA-256 хеш для добавления в категорию")
	flags.StringArrayVar(&cfg.filesToHash, "file-to-hash", nil, "Файл, SHA-256 хеш которого будет вычислен и добавлен в категорию (опцию можно указать несколько раз)")
	flags.StringVar(&cfg.categoryName, "category", "", "Имя категории приложений на KSC сервере для наполнения")

	_ = rootCmd.MarkFlagRequired("username")
	_ = rootCmd.MarkFlagRequired("category")
}

func Execute() error {
	return rootCmd.Execute()
}
