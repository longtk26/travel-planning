package rules

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/longtk26/travel-planning/backend/pkg/textnorm"
)

// VietQR (NAPAS 247) is an EMVCo merchant-presented QR: a string of TLV fields (2-digit id, 2-digit length, value)
// ending with a CRC. A member's bank QR carries the bank's BIN and the account number; we keep only those (E7-S6)
// and draw a new QR per transfer with the amount and a memo, so the payer's banking app opens filled in (E7-S5).

const (
	napasGUID       = "A000000727"
	serviceAccount  = "QRIBFTTA" // transfer to an account
	serviceCard     = "QRIBFTTC" // transfer to a card number
	maxMemoLen      = 25         // banks cut longer transfer contents; ASCII only
	maxAccountChars = 19
)

var (
	ErrNotVietQR      = errors.New("this QR is not a Vietnamese bank account QR (VietQR)")
	ErrQRChecksum     = errors.New("the QR could not be read correctly (checksum mismatch)")
	ErrAccountInvalid = errors.New("account number must be 6 to 19 letters or digits")
)

// BankAccount is what a VietQR identifies.
type BankAccount struct {
	BIN     string // 6-digit bank identification number
	Account string // account (or card) number
	Name    string // account holder, when the QR includes it (tag 59)
}

type tlv struct{ id, value string }

func parseTLV(s string) ([]tlv, error) {
	var out []tlv
	for len(s) > 0 {
		if len(s) < 4 {
			return nil, ErrNotVietQR
		}
		n, err := strconv.Atoi(s[2:4])
		if err != nil || len(s) < 4+n {
			return nil, ErrNotVietQR
		}
		out = append(out, tlv{s[:2], s[4 : 4+n]})
		s = s[4+n:]
	}
	return out, nil
}

func field(fields []tlv, id string) string {
	for _, f := range fields {
		if f.id == id {
			return f.value
		}
	}
	return ""
}

// ParseVietQR reads a bank QR's payload (the text a QR scanner returns).
func ParseVietQR(payload string) (BankAccount, error) {
	payload = strings.TrimSpace(payload)
	if len(payload) < 8 || !strings.HasPrefix(payload, "000201") {
		return BankAccount{}, ErrNotVietQR
	}
	fields, err := parseTLV(payload)
	if err != nil {
		return BankAccount{}, err
	}
	if crc := field(fields, "63"); crc != "" {
		body := payload[:len(payload)-len(crc)]
		if !strings.EqualFold(crc, CRC16(body)) {
			return BankAccount{}, ErrQRChecksum
		}
	}
	merchant, err := parseTLV(field(fields, "38"))
	if err != nil || field(merchant, "00") != napasGUID {
		return BankAccount{}, ErrNotVietQR
	}
	beneficiary, err := parseTLV(field(merchant, "01"))
	if err != nil {
		return BankAccount{}, ErrNotVietQR
	}
	acc := BankAccount{BIN: field(beneficiary, "00"), Account: field(beneficiary, "01"), Name: strings.TrimSpace(field(fields, "59"))}
	if len(acc.BIN) != 6 || !isDigits(acc.BIN) {
		return BankAccount{}, ErrNotVietQR
	}
	if err := ValidateAccount(acc.Account); err != nil {
		return BankAccount{}, ErrNotVietQR
	}
	return acc, nil
}

// ValidateAccount checks an account number typed by hand or read from a QR.
func ValidateAccount(account string) error {
	if len(account) < 6 || len(account) > maxAccountChars {
		return ErrAccountInvalid
	}
	for _, r := range account {
		if !(r >= '0' && r <= '9') && !(r >= 'A' && r <= 'Z') && !(r >= 'a' && r <= 'z') {
			return ErrAccountInvalid
		}
	}
	return nil
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

func tag(id, value string) string { return fmt.Sprintf("%s%02d%s", id, len(value), value) }

// BuildVietQR returns the payload of a one-off QR to pay amountVnd to the account with the memo as transfer content.
// The QR is "dynamic" (point of initiation 12) when it carries an amount.
func BuildVietQR(acc BankAccount, amountVnd int64, memo string) string {
	beneficiary := tag("00", acc.BIN) + tag("01", acc.Account)
	service := serviceAccount
	if len(acc.Account) == 16 && isDigits(acc.Account) && strings.HasPrefix(acc.Account, "9704") {
		service = serviceCard
	}
	var b strings.Builder
	b.WriteString(tag("00", "01"))
	if amountVnd > 0 {
		b.WriteString(tag("01", "12"))
	} else {
		b.WriteString(tag("01", "11"))
	}
	b.WriteString(tag("38", tag("00", napasGUID)+tag("01", beneficiary)+tag("02", service)))
	b.WriteString(tag("53", "704")) // VND
	if amountVnd > 0 {
		b.WriteString(tag("54", strconv.FormatInt(amountVnd, 10)))
	}
	b.WriteString(tag("58", "VN"))
	if memo = TransferMemo(memo); memo != "" {
		b.WriteString(tag("62", tag("08", memo)))
	}
	b.WriteString("6304")
	return b.String() + CRC16(b.String())
}

// TransferMemo makes text safe as a transfer content: no diacritics, upper-case letters, digits and single spaces,
// at most 25 characters.
func TransferMemo(s string) string {
	var b strings.Builder
	for _, word := range strings.Fields(s) {
		w := strings.ToUpper(textnorm.SearchKey(word))
		if w == "" {
			continue
		}
		if b.Len() > 0 {
			if b.Len()+1+len(w) > maxMemoLen {
				break
			}
			b.WriteByte(' ')
		} else if len(w) > maxMemoLen {
			w = w[:maxMemoLen]
		}
		b.WriteString(w)
	}
	return b.String()
}

// CRC16 is CRC-16/CCITT-FALSE (poly 0x1021, init 0xFFFF) as 4 upper-case hex digits, as EMVCo QR requires.
func CRC16(s string) string {
	crc := uint16(0xFFFF)
	for i := 0; i < len(s); i++ {
		crc ^= uint16(s[i]) << 8
		for range 8 {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return fmt.Sprintf("%04X", crc)
}
