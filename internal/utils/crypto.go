package utils

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math/big"
	"os"
	"regexp"
	"strings"
	"time"
)

func GenerateRandomToken(length int) (string, error) {
	const pool = "AB01234PQRC5VWXYZ6KLMNO789FGHIJSTDEU"
	token := make([]byte, length)

	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(pool))))

		if err != nil{
			slog.Info("[ERROR] GenerateRandomToken: An error occured while generating a random token", "Error Details", err)
			return "", err
		}

		token[i] = pool[num.Int64()]
	}
	
	return  string(token), nil
}

func GenerateRandomNumericToken() (string, error){
	max := big.NewInt(999999)
	num, err := rand.Int(rand.Reader, max)
	if err != nil{
		slog.Info("[ERROR] GenerateRandomNumericToken: An error occured while generating a random numeric token", "Error Details", err)
		return "", err
	}
	randomDigits := num.Int64() + 100000

	return  fmt.Sprintf("%d-%d", randomDigits, time.Now().UnixNano()%100000), nil
}

func GenerateInvoiceToken(businessName string) (string, error) {
	max := big.NewInt(999999)
	num, err := rand.Int(rand.Reader, max)
	if err != nil {
		slog.Info("[ERROR] GenerateRandomNumericToken: An error occurred while generating a random numeric token", "Error Details", err)
		return "", err
	}
	randomDigits := num.Int64() + 100000

	reg := regexp.MustCompile(`[^a-zA-Z0-9]+`)
	cleanName := strings.ToUpper(reg.ReplaceAllString(businessName, ""))

	if cleanName == "" {
		cleanName = "INV-"
	}

	
	invoiceToken := fmt.Sprintf("INV-%s-%d-%d", cleanName, randomDigits, time.Now().UnixNano()%100000)

	return invoiceToken, nil
}

func GenerateHashSignature(id string) string {
	h := hmac.New(sha512.New, []byte(os.Getenv("SECRET_KEY")))
	h.Write([]byte(id))
	signature := hex.EncodeToString(h.Sum(nil))

	return signature
}

func ConfirmHashedSignature(id, signature string) bool {
	return GenerateHashSignature(id) == signature
}