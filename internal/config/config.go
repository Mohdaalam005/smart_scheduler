package config

import (
    "bufio"
    "log"
    "os"
    "strings"
)

// Config holds application configuration loaded from environment variables.
type Config struct {
    AppPort   string
    DBHost    string
    DBPort    string
    DBUser    string
    DBPass    string
    DBName    string
    SSLMode   string
}

// Load reads environment variables and returns a Config.
func Load() Config {
    // Load from config.env file if it exists
    loadEnvFile("config.env")
    
    cfg := Config{
        AppPort: getEnv("APP_PORT", "8080"),
        DBHost:  getEnv("DB_HOST", "localhost"),
        DBPort:  getEnv("DB_PORT", "5432"),
        DBUser:  getEnv("DB_USER", "postgres"),
        DBPass:  getEnv("DB_PASSWORD", "root"),
        DBName:  getEnv("DB_NAME", "smart_scheduler"),
        SSLMode: getEnv("DB_SSLMODE", "disable"),
    }
    return cfg
}

// loadEnvFile loads environment variables from a file
func loadEnvFile(filename string) {
    file, err := os.Open(filename)
    if err != nil {
        log.Printf("Warning: config file %s not found, using system environment variables", filename)
        return
    }
    defer file.Close()

    log.Printf("Loading configuration from %s", filename)
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        line := strings.TrimSpace(scanner.Text())
        if line == "" || strings.HasPrefix(line, "#") {
            continue
        }
        
        parts := strings.SplitN(line, "=", 2)
        if len(parts) == 2 {
            key := strings.TrimSpace(parts[0])
            value := strings.TrimSpace(parts[1])
            // Always set from config file, overriding system environment
            os.Setenv(key, value)
            log.Printf("Set %s from config file", key)
        }
    }
}

func getEnv(key, def string) string {
    if v, ok := os.LookupEnv(key); ok && v != "" {
        return v
    }
    return def
}

// DSN returns a postgres DSN string.
func (c Config) DSN() string {
    // TimeZone=UTC ensures timestamps use UTC
    return "host=" + c.DBHost + " port=" + c.DBPort + " user=" + c.DBUser + " password=" + c.DBPass + " dbname=" + c.DBName + " sslmode=" + c.SSLMode + " TimeZone=UTC"
}

func (c Config) LogSafe() {
    // Print non-sensitive bits for debugging
    log.Printf("db host=%s port=%s name=%s sslmode=%s", c.DBHost, c.DBPort, c.DBName, c.SSLMode)
}


