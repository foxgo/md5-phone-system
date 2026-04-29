package hash

import (
	"crypto/md5"
	"fmt"
)

func SumPhone(phone string) [16]byte {
	return md5.Sum([]byte(phone))
}

func PhoneString(phone uint64) string {
	return fmt.Sprintf("%011d", phone)
}