package main

import (
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
)

// Reads Coinbase CDP API JSON (fields: name, privateKey) and attempts a market_trades subscribe with JWT.
func main() {
	jsonPath := flag.String("json", "/Users/brianbarrecchia/Downloads/cdp_api_key-2.json", "Path to Coinbase key JSON")
	product := flag.String("product", "BTC-USD", "Product to subscribe")
	wsURL := flag.String("ws", "wss://advanced-trade-ws.coinbase.com", "Coinbase Advanced WS URL")
	flag.Parse()

	keyName, pemKey, err := loadJSON(*jsonPath)

	log.Print(pemKey)

	pemKey = strings.ReplaceAll(pemKey, "{CR}", "\n")
	//pemKey = strings.ReplaceAll(pemKey, "+", "\u002B")

	//pemKey = strings.ReplaceAll(pemKey, "{CR}", "\n")

	log.Print(pemKey)

	if err != nil {
		log.Fatalf("load json: %v", err)
	}

	token, err := generateJWT(keyName, pemKey) //normalizePEM(pemKey))
	if err != nil {
		log.Fatalf("generate jwt: %v", err)
	}

	conn, _, err := websocket.DefaultDialer.Dial(*wsURL, nil)
	if err != nil {
		log.Fatalf("dial ws: %v", err)
	}
	defer conn.Close()

	sub := map[string]any{
		"type":        "subscribe",
		"product_ids": []string{*product},
		"channel":     "market_trades",
		"jwt":         token,
	}
	if err := conn.WriteJSON(sub); err != nil {
		log.Fatalf("send subscribe: %v", err)
	}

	_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		log.Fatalf("read: %v", err)
	}
	fmt.Println(string(data))
}

func loadJSON(path string) (string, string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}
	var v struct {
		Name       string `json:"name"`
		PrivateKey string `json:"privateKey"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return "", "", err
	}
	if v.Name == "" || v.PrivateKey == "" {
		return "", "", errors.New("json missing name or privateKey")
	}
	return v.Name, v.PrivateKey, nil
}

func normalizePEM(s string) string {
	s = strings.TrimSpace(s)
	if strings.Contains(s, "-----BEGIN") {
		return s
	}
	if strings.Contains(s, "\\n") {
		return strings.ReplaceAll(s, "\\n", "\n")
	}
	return s
}

func generateJWT(keyName, privKeyPEM string) (string, error) {
	block, _ := pem.Decode([]byte(privKeyPEM))
	if block == nil {
		return "", errors.New("invalid PEM")
	}
	var priv interface{}
	var err error
	priv, err = x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		if ec, err2 := x509.ParseECPrivateKey(block.Bytes); err2 == nil {
			priv = ec
		} else {
			return "", err
		}
	}
	ecKey, ok := priv.(*ecdsa.PrivateKey)
	if !ok {
		return "", errors.New("not an ECDSA private key; create an ES256 key in Coinbase CDP")
	}
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Issuer:    "cdp",
		Subject:   keyName,
		NotBefore: jwt.NewNumericDate(now),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(2 * time.Minute)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	token.Header["kid"] = keyName
	token.Header["nonce"] = fmt.Sprintf("%x", rand.Uint64())
	return token.SignedString(ecKey)
}
