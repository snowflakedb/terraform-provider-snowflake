package resources

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_containsAccountIdentifierIgnoringCaseAndQuotes(t *testing.T) {
	tests := []struct {
		name     string
		haystack []string
		needle   string
		want     bool
	}{
		{name: "same form", haystack: []string{"MYORG.MYACCOUNT"}, needle: "MYORG.MYACCOUNT", want: true},
		{name: "quoted state, unquoted config", haystack: []string{`"MYORG"."MYACCOUNT"`}, needle: "MYORG.MYACCOUNT", want: true},
		{name: "quoted state, lowercase config", haystack: []string{`"MYORG"."MYACCOUNT"`}, needle: "myorg.myaccount", want: true},
		{name: "unquoted state, lowercase config", haystack: []string{"MYORG.MYACCOUNT"}, needle: "myorg.myaccount", want: true},
		{name: "unquoted state, quoted config", haystack: []string{"MYORG.MYACCOUNT"}, needle: `"MYORG"."MYACCOUNT"`, want: true},
		{name: "another account", haystack: []string{`"MYORG"."MYACCOUNT"`}, needle: "MYORG.OTHER", want: false},
		{name: "another organization", haystack: []string{"MYORG.MYACCOUNT"}, needle: "OTHER.MYACCOUNT", want: false},
		{name: "found among others", haystack: []string{"MYORG.A", `"MYORG"."B"`}, needle: "myorg.b", want: true},
		{name: "needle is not an account", haystack: []string{"MYORG.MYACCOUNT"}, needle: "not_an_account", want: false},
		{name: "empty haystack", haystack: nil, needle: "MYORG.MYACCOUNT", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, containsAccountIdentifierIgnoringCaseAndQuotes(tt.haystack, tt.needle))
		})
	}
}
