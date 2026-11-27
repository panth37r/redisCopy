package rediscore

func Echo(args []Value) Value {
	if len(args) == 2 {
		return Value{Type: "bulk", Bulk: args[1].Bulk}
	}
	return Value{Type: "error", Str: "ERR wrong number of arguments for 'echo' command"}
}

func Ping() Value {
	return Value{Type: "str", Str: "PONG"}
}

func Get(args []Value, s Storage) Value {
	if len(args) == 2 {
		key := args[1].Bulk
		return s.getValue(key)
	}
	return Value{Type: "error", Str: "invalid length of arguments for GET method"}
}

func Set(args []Value, s Storage) Value {
	if len(args) == 3 {
		key := args[1].Bulk
		return s.setValue(key, args[2])
	}
	return Value{Type: "error", Str: "invalid length of arguments for SET command"}
}
