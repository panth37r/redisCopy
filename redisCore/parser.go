package rediscore

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
)

type Value struct {
	Type  string
	Str   string
	Num   int
	Bulk  string
	Array []Value
}

func (v Value) Marshal() []byte {
	switch v.Type {
	case "bulk":
		return fmt.Appendf(nil, "$%d\r\n%s\r\n", len(v.Bulk), v.Bulk)
	case "str":
		return fmt.Appendf(nil, "+%s\r\n", v.Str)
	case "error":
		return fmt.Appendf(nil, "-%s\r\n", v.Str)
	case "nil":
		return fmt.Append(nil, "$-1\r\n")
	case "int":
		return fmt.Appendf(nil, ":%d\r\n", v.Num)
	case "nil-array":
		return fmt.Append(nil, "*-1\r\n")
	case "array":
		n := len(v.Array)
		if n == 0 {
			return fmt.Appendf(nil, "*0\r\n")
		}
		buf := []byte{}
		buf = fmt.Appendf(nil, "*%d\r\n", n)
		for _, val := range v.Array {
			buf = append(buf, val.Marshal()...)
		}
		return buf
	default:
		return nil
	}
}

type Parser struct {
	r *bufio.Reader
}

func (p *Parser) Read() (Value, error) {
	method, err := p.r.ReadByte()
	if err != nil {
		return Value{}, err
	}
	switch method {
	case '*':
		return p.readArray()
	case '$':
		return p.readBulk()
	default:
		return Value{}, errors.New("unknown method")
	}
}

func (p *Parser) readArray() (Value, error) {
	length, err := p.readInteger()
	if err != nil {
		return Value{}, err
	}
	if length == -1 {
		return Value{Type: "null"}, nil
	}
	if length < 0 {
		return Value{}, errors.New("invalid length")
	}
	array := make([]Value, 0, length)
	for range length {
		val, err := p.Read()
		if err != nil {
			return Value{}, err
		}
		array = append(array, val)
	}
	return Value{Type: "array", Array: array}, nil
}

func (p *Parser) readBulk() (Value, error) {
	length, err := p.readInteger()
	if err != nil {
		return Value{}, err
	}
	if length == -1 {
		return Value{Type: "null"}, nil
	}
	if length < 0 {
		return Value{}, errors.New("invalid bulk length")
	}
	buf := make([]byte, length)
	_, err = io.ReadFull(p.r, buf)
	if err != nil {
		return Value{}, err
	}
	_, err = p.readLine()
	if err != nil {
		return Value{}, err
	}
	return Value{Type: "bulk", Bulk: string(buf)}, nil

}

func (p *Parser) readLine() ([]byte, error) {
	res, err := p.r.ReadBytes('\n')
	if err != nil {
		return nil, err
	}
	if len(res) < 2 || res[len(res)-2] != '\r' {
		return nil, errors.New("invalid line ending")
	}
	return res[:len(res)-2], nil
}
func (p *Parser) readInteger() (int, error) {
	resRaw, err := p.readLine()
	if err != nil {
		return 0, err
	}
	res, err := strconv.Atoi(string(resRaw))
	if err != nil {
		return 0, err
	}
	return res, nil
}

func NewParser(rd io.Reader) *Parser {
	return &Parser{r: bufio.NewReader(rd)}
}
