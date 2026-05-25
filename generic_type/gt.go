package main

// 原地反转切片
func reverse[T int | float64](array []T) {
	var length = len(array)
	var left = 0
	var right = length - 1
	for left < right {
		array[left], array[right] = array[right], array[left]
		left++
		right--
	}
}

func main() {
	var array = []int {1, 2, 3, 4, 5}
	reverseInt := reverse[int]  // 选择参数类型，得到非泛型函数
	//reverse(array)  // 也可以直接调用，因为代码会自动推断类型
	reverseInt(array)
	for _, num := range array {
		println(num)
	}
}
