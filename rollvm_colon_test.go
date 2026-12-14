package dicescript

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func newSealDiceCompatVM() *Context {
	vm := NewVM()
	vm.GlobalValueLoadOverwriteFunc = func(_ string, curVal *VMValue) *VMValue {
		if curVal != nil {
			return curVal
		}
		return NewIntVal(0)
	}
	return vm
}

func assertNoColonBalanced(t *testing.T, vm *Context, expr string) {
	t.Helper()
	if vm.parser != nil {
		assert.False(t, vm.parser.cur.data.noColon, "noColon flag leaked for expr: %s", expr)
		assert.Empty(t, vm.parser.cur.data.noColonStack, "noColonStack leaked for expr: %s", expr)
	}
}

func TestTernaryWithoutSpaceBeforeColon(t *testing.T) {
	tests := []struct {
		expr    string
		want    *VMValue
		rest    string
		matched string
	}{
		{expr: "x=5; y=10; 1?x:y", want: ni(5), matched: "x=5; y=10; 1?x:y"},
		{expr: "x=5; y=10; 0?x:y", want: ni(10), matched: "x=5; y=10; 0?x:y"},
		{expr: "x=5; 1?x:2*x", want: ni(5), matched: "x=5; 1?x:2*x"},
		{expr: "x=5; 0?x:2*x", want: ni(10), matched: "x=5; 0?x:2*x"},
		{expr: "a=1; b=2; c=3; 1?a+b:c", want: ni(3), matched: "a=1; b=2; c=3; 1?a+b:c"},
		{expr: "a=1; b=2; c=3; 0?a+b:c", want: ni(3), matched: "a=1; b=2; c=3; 0?a+b:c"},
		{expr: "x=5; 1?x:2*x 原因", want: ni(5), matched: "x=5; 1?x:2*x", rest: " 原因"},
		{expr: "x=5; 0?x:2*x 原因", want: ni(10), matched: "x=5; 0?x:2*x", rest: " 原因"},
		{expr: "x=5; y=10; z=20; 1?(0?x:y):z", want: ni(10), matched: "x=5; y=10; z=20; 1?(0?x:y):z"},
		{expr: "x=5; y=10; z=20; 1?(1?x:y)+1:z", want: ni(6), matched: "x=5; y=10; z=20; 1?(1?x:y)+1:z"},
		{expr: "a:b=42; x=1; 1 ? (a:b)+x:99", want: ni(43), matched: "a:b=42; x=1; 1 ? (a:b)+x:99"},
		{expr: "a:b=42; x=1; 0 ? (a:b)+x:99", want: ni(99), matched: "a:b=42; x=1; 0 ? (a:b)+x:99"},
		{expr: "func f(v){return v+1}; a:b=10; x=2; 1?f(a:b)+x:99", want: ni(13), matched: "func f(v){return v+1}; a:b=10; x=2; 1?f(a:b)+x:99"},
		{expr: "func f(v){return v+1}; a:b=10; x=2; 0?f(a:b)+x:99", want: ni(99), matched: "func f(v){return v+1}; a:b=10; x=2; 0?f(a:b)+x:99"},
		// Compatible colon identifiers in ternary
		{expr: "a:b=42; 1 ? a:b : 0", want: ni(42), matched: "a:b=42; 1 ? a:b : 0"},
		{expr: "a:b=42; 0 ? a:b : 99", want: ni(99), matched: "a:b=42; 0 ? a:b : 99"},
		{expr: "射击:手枪=60; 射击:步枪=80; 1 ? 射击:手枪 : 射击:步枪", want: ni(60), matched: "射击:手枪=60; 射击:步枪=80; 1 ? 射击:手枪 : 射击:步枪"},
		{expr: "射击:手枪=60; 射击:步枪=80; 0 ? 射击:手枪 : 射击:步枪", want: ni(80), matched: "射击:手枪=60; 射击:步枪=80; 0 ? 射击:手枪 : 射击:步枪"},
		{expr: "射击:手枪=60; x=5; 1?x:射击:手枪", want: ni(5), matched: "射击:手枪=60; x=5; 1?x:射击:手枪"},
		{expr: "射击:手枪=60; x=5; 0?x:射击:手枪", want: ni(60), matched: "射击:手枪=60; x=5; 0?x:射击:手枪"},
		{expr: "射击:手枪=60; x=5; 射击:手枪>50?x:2*x", want: ni(5), matched: "射击:手枪=60; x=5; 射击:手枪>50?x:2*x"},
	}

	for _, tc := range tests {
		for _, mode := range []struct {
			name  string
			newVM func() *Context
		}{
			{"bare", NewVM},
			{"defaultZero", newSealDiceCompatVM},
		} {
			vm := mode.newVM()
			err := vm.Run(tc.expr)
			if assert.NoError(t, err, "%s: %s", mode.name, tc.expr) {
				assert.True(t, valueEqual(vm.Ret, tc.want), "%s: %s got=%v want=%v", mode.name, tc.expr, vm.Ret, tc.want)
				assert.Equal(t, tc.matched, vm.Matched, "%s: %s", mode.name, tc.expr)
				assert.Equal(t, tc.rest, vm.RestInput, "%s: %s", mode.name, tc.expr)
			}
			assertNoColonBalanced(t, vm, tc.expr)
		}
	}
}

func TestSliceWithoutSpaceBeforeColon(t *testing.T) {
	tests := []struct {
		expr string
		want *VMValue
	}{
		{expr: "a=1; b=3; [10,20,30,40][a:b]", want: NewArrayVal(ni(20), ni(30))},
		{expr: "a=1; b=3; arr=[10,20,30,40]; arr[a:b]", want: NewArrayVal(ni(20), ni(30))},
		{expr: "a=1; arr=[10,20,30,40]; arr[a:]", want: NewArrayVal(ni(20), ni(30), ni(40))},
		{expr: "b=3; arr=[10,20,30,40]; arr[:b]", want: NewArrayVal(ni(10), ni(20), ni(30))},
		{expr: "a=1; b=3; 'abcdef'[a:b]", want: ns("bc")},
		{expr: "a=1; 'abcdef'[a:]", want: ns("bcdef")},
		{expr: "a=0; b=1; c=3; arr=[10,20,30,40]; arr[a+b:c]", want: NewArrayVal(ni(20), ni(30))},
		{expr: "i:j=1; k:m=3; arr=[10,20,30,40]; arr[i:j : k:m]", want: NewArrayVal(ni(20), ni(30))},
		{expr: "i:j=1; arr=[10,20,30,40]; arr[(i:j):3]", want: NewArrayVal(ni(20), ni(30))},
		{expr: "a=1; b=3; arr=[10,20,30,40]; arr[a:b]=[99]; arr", want: NewArrayVal(ni(10), ni(99), ni(40))},
		{expr: "a=1; arr=[10,20,30,40]; arr[a:]=[99]; arr", want: NewArrayVal(ni(10), ni(99))},
		{expr: "a=1; b=3; arr=[10,20,30,40]; 1?(arr[a:b]):arr", want: NewArrayVal(ni(20), ni(30))},
		{expr: "a=1; b=3; arr=[10,20,30,40]; 0?(arr[a:b]):arr", want: NewArrayVal(ni(10), ni(20), ni(30), ni(40))},
		// Normal item get/set unaffected
		{expr: "i=2; arr=[10,20,30,40]; arr[i]", want: ni(30)},
		{expr: "i=2; arr=[10,20,30,40]; arr[i]=99; arr", want: NewArrayVal(ni(10), ni(20), ni(99), ni(40))},
		{expr: "d={'a:b':7}; d['a:b']", want: ni(7)},
	}

	for _, tc := range tests {
		for _, mode := range []struct {
			name  string
			newVM func() *Context
		}{
			{"bare", NewVM},
			{"defaultZero", newSealDiceCompatVM},
		} {
			vm := mode.newVM()
			err := vm.Run(tc.expr)
			if assert.NoError(t, err, "%s: %s", mode.name, tc.expr) {
				assert.True(t, valueEqual(vm.Ret, tc.want), "%s: %s got=%v want=%v", mode.name, tc.expr, vm.Ret, tc.want)
			}
			assertNoColonBalanced(t, vm, tc.expr)
		}
	}

	// Step slice with identifiers should still be recognized as slice step (not item access)
	for _, vm := range []*Context{NewVM(), newSealDiceCompatVM()} {
		err := vm.Run("a=0; b=4; c=2; arr=[10,20,30,40]; arr[a:b:c]")
		assert.EqualError(t, err, "尚不支持分片步长")
		assertNoColonBalanced(t, vm, "arr[a:b:c]")
	}
}

func TestIdentifierColonBoundariesAndDictExprKey(t *testing.T) {
	// Trailing and consecutive colons are not consumed as part of an identifier
	vm := NewVM()
	err := vm.Run("a=5; a:")
	if assert.NoError(t, err) {
		assert.True(t, valueEqual(vm.Ret, ni(5)))
		assert.Equal(t, "a=5; a", vm.Matched)
		assert.Equal(t, ":", vm.RestInput)
	}

	vm = NewVM()
	err = vm.Run("a=5; a::b")
	if assert.NoError(t, err) {
		assert.True(t, valueEqual(vm.Ret, ni(5)))
		assert.Equal(t, "a=5; a", vm.Matched)
		assert.Equal(t, "::b", vm.RestInput)
	}

	// Legitimate colon-separated identifiers remain intact
	vm = NewVM()
	err = vm.Run("射击:手枪=60; 射击:手枪+10")
	if assert.NoError(t, err) {
		assert.True(t, valueEqual(vm.Ret, ni(70)))
	}

	vm = NewVM()
	err = vm.Run("a:b:c=7; a:b:c*2")
	if assert.NoError(t, err) {
		assert.True(t, valueEqual(vm.Ret, ni(14)))
	}

	// Dict expression key without space before colon
	vm = NewVM()
	err = vm.Run("a=1; b=2; c=3; d={a+b:c}; d['3']")
	if assert.NoError(t, err) {
		assert.True(t, valueEqual(vm.Ret, ni(3)))
	}
	assertNoColonBalanced(t, vm, "dict expr key")

	// Malformed inputs inside colon-sensitive contexts must not leak parser state
	for _, bad := range []string{"1?(x+:2", "arr=[1,2]; arr[a+:b]", "{a+b:"} {
		vm = NewVM()
		_ = vm.Run(bad)
		assertNoColonBalanced(t, vm, bad)
	}
}
