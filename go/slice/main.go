package main

// no channel syncronize the threads, so the threads will run independently and will not wait for each other to finish before proceeding. This

import (
	"fmt"
	"slices"
)

func main() {
	function1()
	function2()
	function3()
	ret := getData()
	fmt.Println(ret)

	a := []int{1, 2, 3}
	modify(a)
	// println print the address of the slice header, not the underlying array, so it will not show the change made by modify function
	// println(a) => [3/3]0xc000016078
	fmt.Println("output of modify", a) // Output: [1 2 3] - the original slice is unchanged

	modify_fixed(&a)
	fmt.Println("output of modify_fixed", a) // Output: [1 2 3 4] - the original slice is modified

	delete()
}

func function1() {
	// ❌ WRONG: Modifying 'b' accidentally changes 'a'
	a := []int{1, 2, 3, 4}
	b := a[1:3]    // b is [2, 3]
	b[0] = 99      // 'a' becomes [1, 99, 3, 4]!
	fmt.Println(a) // Output: [1 99 3 4]
}

func function2() {
	// ❌ WRONG: Overwriting original data during append
	a := []int{1, 2, 3, 4}
	b := a[0:2]       // len=2, cap=4
	b = append(b, 99) // Overwrites index 2 of 'a'! 'a' is now [1, 2, 99, 4]
	fmt.Println(a)    // Output: [1 2 99 4]
}

func function3() {
	// FIXED: Overwriting original data during append
	a := []int{1, 2, 3, 4}
	b := a[0:2:2]     // Sets length to 2 and capacity to 2
	b = append(b, 99) // now it do not Overwrites index 2 of 'a'
	fmt.Println(a)    // Output: [1 2 3 4]
	fmt.Println(b)    // Output: [1 2 99]
}

func getData() []int {
	// ❌ WRONG: Keeping 10,000 integers in memory just for 2 elements
	largeDataset := make([]int, 10000)
	return largeDataset[0:2]
	// The Fix: Copy the needed elements into a fresh, precisely-sized slice so the large array can be safely garbage collected
	// return largeDataset[0:2:2] // Set capacity to 2
	// or
	// ret := make([]int, 2)
	// copy(ret, largeDataset[0:2])
	// return ret
}

// ❌ WRONG: Expecting structural changes to persist
func modify(s []int) {
	s = append(s, 4) // Modifies a local copy of the header
}

// FIXED: Expecting structural changes to persist
func modify_fixed(s *[]int) {
	*s = append(*s, 4) // Modifies the original slice
}

func delete() {
	// ❌ WRONG: Stale slice header
	s := []int{1, 2, 3}
	slices.Delete(s, 1, 2) // Modifies underlying array but updates nothing here
	// 's' still thinks its length is 3!
	fmt.Println("after delete", s) // Output: [1 3 0]

	s = []int{1, 2, 3}
	// The Fix: Assign the result back to 's'
	s = slices.Delete(s, 1, 2)
	fmt.Println("after delete and fix", s) // Output: [1 3]
}
