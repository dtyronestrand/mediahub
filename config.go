package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/dtyronestrand/mediahub/internal/grab"
	"github.com/dtyronestrand/mediahub/internal/hardcover"
	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/qbittorrent"
	"github.com/dtyronestrand/mediahub/internal/sabnzbd"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
	"github.com/joho/godotenv"
)

type Config struct {
	TMDBToken           string `env:"TMDB_TOKEN"`
	ProwlarrURL         string `env:"PROWLARR_URL"`
	ProwlarrAPIKey      string `env:"PROWLARR_API_KEY"`
	QBittorrentURL      string `env:"QBITTORRENT_URL"`
	QBittorrentUsername string `env:"QBITTORRENT_USERNAME"`
	QBittorrentPassword string `env:"QBITTORRENT_PASSWORD"`
	SABnzbdURL          string `env:"SABNZBD_URL"`
	SABnzbdAPIKey       string `env:"SABNZBD_API_KEY"`
	SABnzbdRemotePath   string `env:"SABNZBD_REMOTE_PATH"`
	SABnzbdLocalPath    string `env:"SABNZBD_LOCAL_PATH"`
	MoviesPath          string `env:"MOVIES_PATH"`
	TVPath              string `env:"TV_PATH"`
	HardcoverToken      string `env:"HARDCOVER_TOKEN"`
	BooksPath           string `env:"BOOKS_PATH"`
}

func getConfig() (Config, error) {
	envFile := os.Getenv("ENV_FILE")
	explicitEnvFile := envFile != ""
	if !explicitEnvFile {
		envFile = ".env"
	}
	if err := godotenv.Load(envFile); err != nil {
		if explicitEnvFile || !errors.Is(err, os.ErrNotExist) {
			return Config{}, fmt.Errorf("loading .env file: %w", err)
		}
	}

	var config Config
	if err := env.Parse(&config); err != nil {
		return Config{}, fmt.Errorf("parsing environment variables: %w", err)
	}

	return config, nil
}

func newTMDBClient() (*tmdb.Client, error) {
	cfg, err := getConfig()
	if err != nil {
		return nil, err
	}
	if cfg.TMDBToken == "" {
		return nil, errors.New("TMDB_TOKEN environment variable is not set")
	}
	return tmdb.NewClient(cfg.TMDBToken), nil
}

func newHardcoverClient() (*hardcover.Client, error) {
	cfg, err := getConfig()
	if err != nil {
		return nil, err
	}
	if cfg.HardcoverToken == "" {
		return nil, errors.New("HARDCOVER_TOKEN environment variable is not set")
	}
	return hardcover.NewClient(cfg.HardcoverToken), nil
}
func newIndexerClient() (*indexer.ProwlarrClient, error) {
	cfg, err := getConfig()
	if err != nil {
		return nil, err
	}
	if cfg.ProwlarrAPIKey == "" || cfg.ProwlarrURL == "" {
		return nil, errors.New("PROWLARR_URL and PROWLARR_API_KEY environment variables must be set")
	}
	return indexer.NewProwlarrClient(cfg.ProwlarrURL, cfg.ProwlarrAPIKey), nil
}

func newDownloadClient() (*qbittorrent.Client, error) {
	cfg, err := getConfig()
	if err != nil {
		return nil, err
	}
	if cfg.QBittorrentURL == "" || cfg.QBittorrentUsername == "" || cfg.QBittorrentPassword == "" {
		return nil, errors.New("QBITTORRENT_URL, QBITTORRENT_USERNAME, and QBITTORRENT_PASSWORD environment variables must be set")
	}
	return qbittorrent.NewClient(cfg.QBittorrentURL, cfg.QBittorrentUsername, cfg.QBittorrentPassword)
}

func moviesPath() (string, error) {
	cfg, err := getConfig()
	if err != nil {
		return "", err
	}
	if cfg.MoviesPath == "" {
		return "", errors.New("MOVIES_PATH environment variable must be set")
	}
	return cfg.MoviesPath, nil
}

func tvPath() (string, error) {
	cfg, err := getConfig()
	if err != nil {
		return "", err
	}
	if cfg.TVPath == "" {
		return "", errors.New("TV_PATH environment variable must be set")
	}
	return cfg.TVPath, nil
}

func booksPath() (string, error) {
	cfg, err := getConfig()
	if err != nil {
		return "", err
	}
	if cfg.BooksPath == "" {
		return "", errors.New("BOOKS_PATH environment variable must be set")
	}
	return cfg.BooksPath, nil
}

func newUsenetClient() (*sabnzbd.Client, error) {
	cfg, err := getConfig()
	if err != nil {
		return nil, err
	}
	if cfg.SABnzbdURL == "" || cfg.SABnzbdAPIKey == "" {
		return nil, errors.New("SABNZBD_URL and SABNZBD_API_KEY environment variables must be set")
	}
	return sabnzbd.NewClient(cfg.SABnzbdURL, cfg.SABnzbdAPIKey), nil
}

func withUsenet(torrents *qbittorrent.Client) grab.Downloaders {
	downloaders := grab.Downloaders{Torrents: torrents}
	usenet, err := newUsenetClient()
	if err != nil {
		log.Printf("Usenet downloads disabled: %v", err)
		return downloaders
	}
	downloaders.Usenet = usenet
	return downloaders
}

func usenetPathMapping() (pathMapping, error) {
	cfg, err := getConfig()
	if err != nil {
		return pathMapping{}, err
	}
	return newPathMapping(cfg.SABnzbdRemotePath, cfg.SABnzbdLocalPath)
}
