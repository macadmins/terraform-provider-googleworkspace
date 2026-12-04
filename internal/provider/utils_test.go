package googleworkspace

import (
	"errors"
	"testing"
)

func TestSnakeToCamel(t *testing.T) {
	input := make([]string, 3)
	input[0] = "i_am_snake_case"
	input[1] = "IAmUpperCamelCase"
	input[2] = "iAmAlreadyCamelCase"

	expected := []string{"iAmSnakeCase", "iAmUpperCamelCase", "iAmAlreadyCamelCase"}

	for it, in := range input {
		result := SnakeToCamel(in)

		if result != expected[it] {
			t.Errorf("Failed [%s]: result (%s) did not match expected (%s)", in, result, expected[it])
		}
	}
}

func TestCamelToSnake(t *testing.T) {
	input := make([]string, 3)
	input[0] = "i_am_snake_case"
	input[1] = "IAmUpperCamelCase"
	input[2] = "iAmLowerCamelCase"

	expected := []string{"i_am_snake_case", "i_am_upper_camel_case", "i_am_lower_camel_case"}

	for it, in := range input {
		result := CameltoSnake(in)

		if result != expected[it] {
			t.Errorf("Failed [%s]: result (%s) did not match expected (%s)", in, result, expected[it])
		}
	}
}

func TestIsEmail(t *testing.T) {
	type testCase struct {
		input string
		want  bool
	}

	tests := []testCase{
		{
			input: "",
			want:  false,
		},
		{
			input: "1234567890987654321",
			want:  false,
		},
		{
			input: "example.com",
			want:  false,
		},
		{
			input: "user@example.com",
			want:  true,
		},
	}

	for _, tc := range tests {
		got := isEmail(tc.input)
		if tc.want != got {
			t.Fatalf("expected: %v, got: %v", tc.want, got)
		}
	}
}

func TestIsNonFatalInheritBeforeModifyError(t *testing.T) {
	customURL := errors.New("googleapi: Error 400: Custom url can only be inherited if it is configured in a " +
		"parent Organizational Unit. The following app(s) are violating this: chrome:abc., badRequest")
	installType := errors.New("googleapi: Error 400: Install Type can only be inherited if it is configured in a " +
		"parent Organizational Unit., badRequest")
	other := errors.New("googleapi: Error 400: Invalid value, badRequest")

	if !isNonFatalInheritBeforeModifyError(customURL) {
		t.Error("custom url inherit error must be non-fatal on update")
	}
	if !isNonFatalInheritBeforeModifyError(installType) {
		t.Error("install type inherit error must stay non-fatal on update")
	}
	if isNonFatalInheritBeforeModifyError(other) {
		t.Error("unrelated 400 must stay fatal on update")
	}
	if isNonFatalDeleteError(customURL) {
		t.Error("custom url inherit error must stay fatal on delete")
	}
}
