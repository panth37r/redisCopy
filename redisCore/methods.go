package rediscore

import (
	"context"
	"strconv"
)

func Echo(args []Value) Value {
	if len(args) == 2 {
		return Value{Type: "bulk", Bulk: args[1].Bulk}
	}
	return Value{Type: "error", Str: "ERR wrong number of arguments for 'echo' command"}
}

func Ping() Value {
	return Value{Type: "str", Str: "PONG"}
}
func Rpush(args []Value, l *List) Value {
	if len(args) >= 3 {
		nameList := args[1]
		var c int
		for i := 2; i < len(args); i++ {
			c = l.Rpush(args[i].Bulk, nameList.Bulk)
		}
		return Value{Type: "int", Num: c}

	}
	return Value{Type: "error", Str: "ERR wrong number of arguments"}
}

func Lpush(args []Value, l *List) Value {
	if len(args) >= 3 {
		nameList := args[1]
		var c int
		for i := 2; i < len(args); i++ {
			c = l.Lpush(args[i].Bulk, nameList.Bulk)
		}
		return Value{Type: "int", Num: c}

	}
	return Value{Type: "error", Str: "ERR wrong number of arguments"}
}
func Llen(args []Value, l *List) Value {
	if len(args) == 2 {
		nameList := args[1].Bulk
		return Value{Type: "int", Num: l.Llen(nameList)}

	}
	return Value{Type: "error", Str: "ERR wrong number of arguments"}
}

func BLpop(ctx context.Context, args []Value, l *List) Value {
	if len(args) == 3 {
		nameList := args[1].Bulk
		timeout, err := strconv.ParseFloat(args[2].Bulk, 64)
		if err != nil || timeout < 0 {
			return Value{Type: "error", Str: "ERR invalid timeout argument"}
		}
		value, ok := l.BLpop(ctx, nameList, timeout)
		if !ok {
			return Value{Type: "nil-array"}
		}
		return arrayToValueArray([]string{nameList, value})

	}
	return Value{Type: "error", Str: "ERR wrong number of arguments"}
}

func Lpop(args []Value, l *List) Value {
	if len(args) == 2 {
		nameList := args[1].Bulk
		res, ok := l.Lpop(nameList)
		if !ok {
			return Value{Type: "nil"}
		}
		return Value{Type: "bulk", Bulk: res}
	}
	return Value{Type: "error", Str: "ERR wrong number of arguments"}
}

func LpopN(args []Value, l *List) Value {
	if len(args) == 3 {
		nameList := args[1].Bulk
		n, err := strconv.Atoi(args[2].Bulk)
		if err != nil {
			return Value{Type: "error", Str: "ERR invalid N argument"}
		}
		return arrayToValueArray(l.LpopN(nameList, n))
	}
	return Value{Type: "error", Str: "ERR wrong number of arguments"}
}

// TODO swap code with func
func arrayToValueArray(array []string) Value {
	res := Value{Type: "array", Array: make([]Value, 0, len(array))}
	for _, value := range array {
		res.Array = append(res.Array, Value{Type: "bulk", Bulk: value})
	}
	return res
}

func Lrange(args []Value, l *List) Value {
	if len(args) == 4 {
		nameList := args[1].Bulk
		start, err := strconv.Atoi(args[2].Bulk)
		if err != nil {
			return Value{Type: "error", Str: "invalid index argument"}
		}
		end, err := strconv.Atoi(args[3].Bulk)
		if err != nil {
			return Value{Type: "error", Str: "invalid index argument"}
		}
		valueList := []Value{}
		for _, val := range l.Lrange(nameList, start, end) {
			valueList = append(valueList, Value{Type: "bulk", Bulk: val})
		}
		return Value{Type: "array", Array: valueList}
	}
	return Value{Type: "error", Str: "ERR wrong number of arguments"}
}

func Get(args []Value, s *Storage) Value {
	if len(args) == 2 {
		key := args[1].Bulk
		return s.getValue(key)
	}
	return Value{Type: "error", Str: "invalid length of arguments for GET method"}
}

func Set(args []Value, s *Storage) Value {
	if len(args) == 3 {
		key := args[1].Bulk
		return s.setValue(key, args[2], -1)
	}
	if len(args) == 5 {
		key := args[1].Bulk
		dur, err := ConvertTime(args[3].Bulk, args[4].Bulk)
		if err != nil {
			return Value{Type: "error", Str: "invalid duration"}
		}
		return s.setValue(key, args[2], dur)

	}
	return Value{Type: "error", Str: "invalid length of arguments for SET command"}
}
