package utils

import (
	"crypto/rand"
	"fmt"
	"log/slog"
	"math/big"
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

	return  fmt.Sprintf("INV-%d-%d", randomDigits, time.Now().UnixNano()%100000), nil
}