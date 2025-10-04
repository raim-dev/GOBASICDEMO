package endereco

import "testing"

type testCases struct {
	input    string
	expected string
}

func TestAddressType(t *testing.T) {

	testCases := []testCases{
		{input: "Street BAC 123", expected: "Street"},
		{input: "Avenue CDE 456", expected: "Avenue"},
		{input: "Road XYZ 789", expected: "Road"},
		//{input: "Boulevard ABC 101", expected: "Type not found"},
		//{input: " ", expected: "Type not found"},
		{input: "ROAD", expected: "Road"},
	}

	// test := "Road BAC 123"
	// expected := "Street"
	// result := AddressType(test)

	// if result != expected {
	// 	t.Errorf("Expected %s, but got %s", expected, result)
	// }
	for _, tc := range testCases {
		result := AddressType(tc.input)
		if result != tc.expected {
			t.Errorf("For input %s, expected %s, but got %s", tc.input, tc.expected, result)
		}
	}
}

func TestSomething(t *testing.T) {
	test := "Road BAC 123"
	expected := "Street"
	result := AddressType(test)

	if result != expected {
		t.Errorf("Expected %s, but got %s", expected, result)
	}
}
