type Value struct {
	val string
	timestamp int
}

type TimeMap struct {
	timeMap map[string][]Value
}

func Constructor() TimeMap {
	return TimeMap{timeMap: make(map[string][]Value)}
}

func (this *TimeMap) Set(key string, value string, timestamp int) {
	if this.timeMap[key] == nil {
		this.timeMap[key] = make([]Value, 0)
	}
	this.timeMap[key] = append(this.timeMap[key], Value{val: value, timestamp: timestamp})
}

func (this *TimeMap) Get(key string, timestamp int) string {
	if this.timeMap[key] == nil {return ""}
	vals := this.timeMap[key]
	left, right := 0, len(vals)-1
	var result *Value
	for left <= right {
		mid := left + (right - left)/2
		timeMid := vals[mid].timestamp
		if timeMid <= timestamp{
			if result == nil || result.timestamp < timeMid{
				result = &vals[mid]
			}
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	if result == nil {return ""}
	return result.val
}
