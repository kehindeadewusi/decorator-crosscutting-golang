package caching

type Cacheable interface {
	Add(item interface{}, key string)
	Remove(key string)
	Get(key string) (interface{}, bool)
}

type SimpleCache struct{
	store map[string]interface{}
}

func (sc *SimpleCache) Add(item interface{}, key string) {
	println("Item Cached: ", key)
}

func (sc *SimpleCache) Remove(key string) {
	println("Item Removed from Cache: ", key)
}

func (sc *SimpleCache) Get(key string) (interface{}, bool) {
	println("Getting Item from Cache: ", key)
	if item, exists := sc.store[key]; exists {
		return item, true
	}
	return nil, false
}
