package rediscore

import (
	"context"
	"slices"
	"sync"
	"time"
)

type List struct {
	mu      sync.Mutex
	listMap map[string]*listValue
	chanMap map[string][]chan string
}
type listValue struct {
	values  []string
	counter int
}

func NewList() *List {
	return &List{listMap: make(map[string]*listValue), mu: sync.Mutex{}, chanMap: make(map[string][]chan string)}
}

func (l *List) getWaiterLocked(nameList string) (chan string, bool) {
	chs, ok := l.chanMap[nameList]
	if ok {
		if len(chs) > 0 { //мало ли
			ch := chs[0]
			chs[0] = nil
			l.chanMap[nameList] = l.chanMap[nameList][1:]
			if len(l.chanMap[nameList]) == 0 {
				delete(l.chanMap, nameList)
			}
			return ch, true
		}
	}
	return nil, false
}

func (l *List) pushWaiterLocked(nameList string) chan string {
	out := make(chan string, 1)
	l.chanMap[nameList] = append(l.chanMap[nameList], out)
	return out
}

func (l *List) removeWaiterLocked(nameList string, target chan string) {
	chs := l.chanMap[nameList]
	for i, ch := range chs {
		if ch == target {
			l.chanMap[nameList] = slices.Delete(l.chanMap[nameList], i, i+1)
			if len(l.chanMap[nameList]) == 0 {
				delete(l.chanMap, nameList)
			}
			break
		}
	}
}

func (l *List) Rpush(value string, nameList string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if ch, ok := l.getWaiterLocked(nameList); ok {
		ch <- value
		return 1
	}
	if namedList, ok := l.listMap[nameList]; ok {
		namedList.values = append(namedList.values, value)
		namedList.counter++
		return namedList.counter
	}
	namedList := &listValue{values: []string{value}, counter: 1}
	l.listMap[nameList] = namedList
	return namedList.counter
}
func (l *List) Lpush(value string, nameList string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if ch, ok := l.getWaiterLocked(nameList); ok {
		ch <- value
		return 1
	}
	if namedList, ok := l.listMap[nameList]; ok {
		newList := make([]string, 0, namedList.counter+1)
		newList = append(newList, value)
		newList = append(newList, namedList.values...)
		namedList.values = newList
		namedList.counter++
		return namedList.counter
	}
	namedList := &listValue{values: []string{value}, counter: 1}
	l.listMap[nameList] = namedList
	return namedList.counter
}

func (l *List) BLpop(ctx context.Context, nameList string, n float64) (string, bool) {
	l.mu.Lock()
	val, ok := l.lpopLocked(nameList)
	if ok {
		l.mu.Unlock()
		return val, true
	}

	valCh := l.pushWaiterLocked(nameList)
	l.mu.Unlock()

	if n > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(float64(time.Second)*n))
		defer cancel()
	}
	select {
	case <-ctx.Done():
		l.mu.Lock()
		l.removeWaiterLocked(nameList, valCh)
		l.mu.Unlock()
		select {
		case val := <-valCh:
			return val, true
		default:
			return "", false
		}

	case res := <-valCh:
		return res, true
	}

}

func (l *List) LpopN(nameList string, n int) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	n = min(l.llenLocked(nameList), n)
	res := []string{}
	for ; n > 0; n-- {
		value, ok := l.lpopLocked(nameList)
		if !ok {
			break
		}
		res = append(res, value)
	}
	return res
}

func (l *List) Lpop(nameList string) (string, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.lpopLocked(nameList)
}
func (l *List) lpopLocked(nameList string) (string, bool) {
	if namedList, ok := l.listMap[nameList]; ok {
		if namedList.counter == 0 {
			delete(l.listMap, nameList)
			return "", false
		}
		value := namedList.values[0]
		namedList.values[0] = ""
		namedList.values = namedList.values[1:]
		namedList.counter--
		if namedList.counter == 0 {
			delete(l.listMap, nameList)
		}
		return value, true
	}
	return "", false
}

func (l *List) Llen(nameList string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.llenLocked(nameList)
}
func (l *List) llenLocked(nameList string) int {
	if namedList, ok := l.listMap[nameList]; ok {
		return namedList.counter
	}
	return 0
}

func (l *List) Lrange(nameList string, start, end int) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	curList, ok := l.listMap[nameList]
	if !ok {
		return []string{}
	}
	if start < 0 {
		start = max(curList.counter+start, 0)
	}
	if end < 0 {
		end = curList.counter + end
	}

	if start >= curList.counter || start > end {
		return []string{}
	}
	if end >= curList.counter {
		end = curList.counter - 1
	}
	res := make([]string, end-start+1)
	copy(res, curList.values[start:end+1])
	return res
}
