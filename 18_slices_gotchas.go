package main

import "fmt"

// 1. Modifying an element WORKS because both sticky notes point to the same boxes
func changeFirst(nums []int) {
	nums[0] = 99
}

// 2. Appending FAILS to update the caller because only the local sticky note gets updated
func appendBroken(nums []int) {
	//nums inside appendBroken is a copy of s's header (len=3, cap=3). 
	// When append runs, nums allocates a new backing array of size 6 (len=4, cap=6), 
	// while pass()'s s still points to the old array of size 3 (len=3, cap=3).
	nums = append(nums, 40)
	fmt.Println("Inside appendBroken: ", nums) // [99 20 30 40]
}

// 3. Returning the updated slice FIXES it by giving the caller the new sticky note
func appendFixed(nums []int) []int {
	nums = append(nums, 40)
	return nums
}

func pass() {
	s := []int{10, 20, 30}

	// Step 1: Element mutation persists
	changeFirst(s)
	fmt.Println("After changeFirst:   ", s) // [99 20 30]

	// Step 2: Append disappears in pass()
	appendBroken(s)
	fmt.Println("After appendBroken:  ", s) // [99 20 30] <-- 40 is missing!

	// Step 3: Capturing the returned slice updates s
	s = appendFixed(s)
	fmt.Println("After appendFixed:   ", s) // [99 20 30 40]
}

// 1. Pass by VALUE: Copies all 3 elements. Original is untouched.
func modifyCopy(arr [3]int) {
	arr[0] = 99
}

// 2. Pass by POINTER: Shares the original array. Original is modified.
func modifyOriginal(arr *[3]int) {
	arr[0] = 99 // Go automatically dereferences (*arr)[0]
}

func printAll(items []int) {
	items[0] = 99
	fmt.Println(items)
}


func main(){

	var s []int // uninitialized slice, nil slice
	fmt.Println(s, len(s), cap(s)) // [] 0 0
	
	p := []int{} // initialized slice, empty slice
	fmt.Println(p, len(p), cap(p)) // [] 0 0

	q := make([]int, 0) // initialized slice, empty slice
	fmt.Println(q, len(q), cap(q)) // [] 0 0
	// nil slices and empty slices are different.
	fmt.Println(s == nil) // true
	fmt.Println(p == nil) // false
	fmt.Println(q == nil) // false

	a := []int{10, 20, 30, 40}
	b := a[1:3] // b = [20, 30], len=2, cap=3 (shares a's backing array!)

	b = append(b, 99) // Overwrites a[3] because b had cap=3!
	fmt.Println(a)    // [10 20 30 99] <-- 'a' was silently corrupted!

	// To avoid this, make a copy of the slice before appending:
	a = []int{10, 20, 30, 40}
	b = a[1:3] // b = [20, 30], len=2, cap=3 (shares a's backing array!)

	c := make([]int, len(b)) // Create a new slice with the same length as b
	copy(c, b)               // Copy the contents of b into c

	c = append(c, 99)		// Append to c, which has its own backing array
	fmt.Println(a)           // [10 20 30 40] <-- 'a' is unchanged!
	fmt.Println(c)           // [20 30 99]

	// Another way to avoid this is to use a full slice expression to limit the capacity of the new slice:
	//The capacity stops at index 3 —do NOT touch Index 3.
	//Now append is forced to buy new boxes instead of overwriting the original array.
	b = a[1:3:3] // len=2, cap=2 (max - low = 3 - 1 = 2)
	b = append(b, 99) // Allocates new array; 'a' stays [10 20 30 40]
	fmt.Println(a) // [10 20 30 40]
	fmt.Println(b) // [20 30 99]

	pass()

	nums := [3]int{10, 20, 30} //array of 3 integers
	fmt.Println("Before modifyCopy:   ", nums) // [10 20 30]

	modifyCopy(nums)
	fmt.Println("After modifyCopy:    ", nums) // [10 20 30] (Unchanged!)

	modifyOriginal(&nums)
	fmt.Println("After modifyOriginal:", nums) // [99 20 30] (Changed!)

	arr := [3]int{10, 20, 30}
	printAll(arr[:]) // arr[:] creates a slice pointing directly to arr!
	fmt.Println(arr) // [99 20 30]

}