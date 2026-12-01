// map数据结构
package main

// map是go中使用最频繁的数据结构之一
// 这个相比于切片来说，map的底层实现要复杂很多
// 和其他变成语言不同的是，go中的map不是标准库提供的，
// 而是内置的，go语言本身就支持map
// go采用的是哈希表实现的

// map的结构体如下：
// A header for a Go map.
// type hmap struct {
//   // Note: the format of the hmap is also encoded in cmd/compile/internal/reflectdata/reflect.go.
//   // Make sure this stays in sync with the compiler's definition.
//   count     int // # live cells == size of map.  Must be first (used by len() builtin)
//   flags     uint8
//   B         uint8  // log_2 of # of buckets (can hold up to loadFactor * 2^B items)
//   noverflow uint16 // approximate number of overflow buckets; see incrnoverflow for details
//   hash0     uint32 // hash seed

//   buckets    unsafe.Pointer // array of 2^B Buckets. may be nil if count==0.
//   oldbuckets unsafe.Pointer // previous bucket array of half the size, non-nil only when growing
//   nevacuate  uintptr        // progress counter for evacuation (buckets less than this have been evacuated)

//   extra *mapextra // optional fields
// }
// count 表示hmap中的元素数量，结果和len(map)返回的结果一致
// flags hmap的标志位，用于表示hmap处于什么状态
// 有这些状态
// const (
// iterator     = 1 // 迭代器正在使用桶
// oldIterator  = 2 // 迭代器正在使用旧桶
// hashWriting  = 4 // 一个协程正在写入hmap
// sameSizeGrow = 8 // 正在等量扩容
//)
// B hmap中的哈希桶的数量1<<B
// noverflow hmap中溢出桶的大致数量
// hash0 哈希种子，在hmap被创建时指定，用于计算哈希值
// buckets 存在hmap在扩容前哈希桶数组的指针
// oldbuckets 存放hmap在扩容前哈希桶数组的指针
// extra 存放着hmap中的溢出桶，溢出桶指的是，当前桶已经满了
// 创建新的桶来存在元素，新创建的桶就是溢出桶
// hmap中的buckets也就是桶切片指针，在go中对应的结构为runtime.bmap
// A bucket for a Go map.
// type bmap struct {
//   tophash [bucketCnt]uint8
// }
// 从上面可以看到它只是一个tohash的字段
// 该字段是用来存在每个字段的高8位。不过实际上来说bmap的字段不止这些
// 这是因为map可以存储各种类型的键值对
// 所以需要在编译时根据类型来推导占用的内存空间

// map内容挺多的后面在完善

func main() {}
