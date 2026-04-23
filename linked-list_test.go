package main

import (
	"testing"
)

func TestLinkedListAppend(t *testing.T) {
	testValues := []int{1, 2, 3, 4, 5, 4, 3, 2, 1, 0}
	ll := CreateLinkedList([]int{})

	for _, el := range testValues {
		ll.Append(el)
	}

	n := ll.Root()
	for _, el := range testValues {
		if n.value != el {
			t.Errorf("unexpected list element. Expected: '%v' but got '%v'", el, n.value)
		}
		n = n.Next()
	}
}

func TestGetMiddleNode(t *testing.T) {
	type TestCase struct {
		testValues    []int
		expectedValue int
	}
	testCases := []TestCase{
		{
			testValues:    []int{1, 2},
			expectedValue: 1,
		},
		{
			testValues:    []int{1, 2, 3},
			expectedValue: 2,
		},
		{
			testValues:    []int{1},
			expectedValue: 1,
		},
		{
			testValues:    []int{1, 2, 3, 4},
			expectedValue: 2,
		},
		{
			testValues:    []int{1, 2, 3, 4, 5},
			expectedValue: 3,
		},
	}

	for _, testCase := range testCases {
		ll := CreateLinkedList(testCase.testValues)

		result := ll.FindMiddle().value
		if result != testCase.expectedValue {
			t.Errorf("Expected middle node: '%v' but got '%v'",
				testCase.expectedValue,
				result,
			)
		}
	}
}

func TestReverseIterative(t *testing.T) {
	testCases := []struct {
		llValues []int
		expect   []int
	}{
		{
			llValues: []int{},
			expect:   []int{},
		},
		{
			llValues: []int{1},
			expect:   []int{1},
		},
		{
			llValues: []int{1, 2},
			expect:   []int{2, 1},
		},
		{
			llValues: []int{1, 2, 3},
			expect:   []int{3, 2, 1},
		},
		{
			llValues: []int{1, 2, 3, 4, 5, 6, 7},
			expect:   []int{7, 6, 5, 4, 3, 2, 1},
		},
	}

	for _, testCase := range testCases {
		ll := CreateLinkedList(testCase.llValues)
		ll.ReverseIterative()

		if ll.Len() != len(testCase.expect) {
			t.Errorf(
				"Reversed linked list has wrong length, expected %v got %v",
				len(testCase.expect),
				ll.Len(),
			)
		}

		n := ll.Root()
		for _, v := range testCase.expect {
			if n.value != v {
				t.Errorf(
					"Expected reversed linked list. Got %v instead of %v",
					n.value,
					v,
				)
			}
			n = n.Next()
		}

		if len(testCase.expect) > 0 && ll.Root().value != testCase.expect[0] {
			t.Errorf("Wrong root after reversal, got %v expected %v",
				ll.Root(),
				testCase.expect[0],
			)
		}
	}
}

