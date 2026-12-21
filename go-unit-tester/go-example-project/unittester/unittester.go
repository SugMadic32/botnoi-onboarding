package unittester

import (
	mth "go-example-project/mathUtil"

	test "github.com/JohnFarmers/go-unit-tester"
)

func init() {
	// UnitTest(function, expected result, inputs, checkTypeOnly, detailedLog)
	test.UnitTest(mth.Add, []interface{}{5}, []interface{}{2, 3}, false, true)
	test.UnitTest(mth.Subtract, []interface{}{2}, []interface{}{10, 8}, false, true)
	test.UnitTest(mth.Multiply, []interface{}{10}, []interface{}{5, 2}, false, true)

	// This one is wrong on purpose (2 + 2 is not 5), so you can see a FAIL
	test.UnitTest(mth.Add, []interface{}{5}, []interface{}{2, 2}, false, true)
}
