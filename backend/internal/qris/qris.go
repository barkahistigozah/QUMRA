package qris

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrInvalidPayload = errors.New("invalid qris payload")

type tagValue struct {
	tag   string
	value string
}

func GenerateDynamicPayload(staticPayload string, amount int64) (string, error) {
	if amount <= 0 {
		return "", ErrInvalidPayload
	}
	payload := strings.TrimSpace(staticPayload)
	payload = stripCRC(payload)
	tags, err := parseTLV(payload)
	if err != nil {
		return "", err
	}

	amountValue := strconv.FormatInt(amount, 10)
	amountTag := tagValue{tag: "54", value: amountValue}
	next := make([]tagValue, 0, len(tags)+1)
	inserted := false
	for _, tag := range tags {
		if tag.tag == "54" {
			if !inserted {
				next = append(next, amountTag)
				inserted = true
			}
			continue
		}
		if !inserted && tag.tag == "58" {
			next = append(next, amountTag)
			inserted = true
		}
		next = append(next, tag)
	}
	if !inserted {
		next = append(next, amountTag)
	}

	body := encodeTLV(next)
	bodyWithCRC := body + "6304"
	return bodyWithCRC + crc16CCITT(bodyWithCRC), nil
}

func stripCRC(payload string) string {
	index := strings.LastIndex(payload, "6304")
	if index >= 0 && index+8 == len(payload) {
		return payload[:index]
	}
	return payload
}

func parseTLV(payload string) ([]tagValue, error) {
	if len(payload) < 4 {
		return nil, ErrInvalidPayload
	}
	tags := make([]tagValue, 0)
	for i := 0; i < len(payload); {
		if i+4 > len(payload) {
			return nil, ErrInvalidPayload
		}
		tag := payload[i : i+2]
		length, err := strconv.Atoi(payload[i+2 : i+4])
		if err != nil || length < 0 {
			return nil, ErrInvalidPayload
		}
		i += 4
		if i+length > len(payload) {
			return nil, ErrInvalidPayload
		}
		tags = append(tags, tagValue{tag: tag, value: payload[i : i+length]})
		i += length
	}
	if len(tags) == 0 || tags[0].tag != "00" {
		return nil, ErrInvalidPayload
	}
	return tags, nil
}

func encodeTLV(tags []tagValue) string {
	var builder strings.Builder
	for _, tag := range tags {
		builder.WriteString(tag.tag)
		builder.WriteString(fmt.Sprintf("%02d", len(tag.value)))
		builder.WriteString(tag.value)
	}
	return builder.String()
}

func crc16CCITT(payload string) string {
	var crc uint16 = 0xFFFF
	for _, b := range []byte(payload) {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return fmt.Sprintf("%04X", crc)
}
