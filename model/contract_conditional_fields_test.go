package model

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestContractConditionalFieldsSingleAndList(t *testing.T) {
	trueValue, falseValue := true, false
	tests := []struct {
		name          string
		fields        string
		wantSupported *bool
		wantTypes     []string
	}{
		{
			name:          "supported_and_unknown_type",
			fields:        `,"conditionalOrderSupported":true,"availableConditionalOrderTypes":["LMT","FUTURE_ORDER_TYPE"]`,
			wantSupported: &trueValue,
			wantTypes:     []string{"LMT", "FUTURE_ORDER_TYPE"},
		},
		{
			name:          "false_and_empty_array",
			fields:        `,"conditionalOrderSupported":false,"availableConditionalOrderTypes":[]`,
			wantSupported: &falseValue,
			wantTypes:     []string{},
		},
		{name: "explicit_nulls", fields: `,"conditionalOrderSupported":null,"availableConditionalOrderTypes":null`},
		{name: "missing_fields"},
		{
			name:          "false_and_missing_types",
			fields:        `,"conditionalOrderSupported":false`,
			wantSupported: &falseValue,
		},
		{
			name:      "null_supported_and_empty_types",
			fields:    `,"conditionalOrderSupported":null,"availableConditionalOrderTypes":[]`,
			wantTypes: []string{},
		},
		{
			name:      "missing_supported_and_unknown_type",
			fields:    `,"availableConditionalOrderTypes":["FUTURE_ORDER_TYPE"]`,
			wantTypes: []string{"FUTURE_ORDER_TYPE"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			payload := `{"contractId":9007199254740993,"conid":17,"symbol":"AAPL","secType":"STK"` + tc.fields + `}`
			check := func(t *testing.T, contract Contract) {
				t.Helper()
				// Assignment also verifies the existing public ID type remains int64.
				var contractID int64 = contract.ContractId
				if contractID != 9007199254740993 || contract.Conid != 17 {
					t.Fatalf("contractId/conid changed: %+v", contract)
				}
				if !reflect.DeepEqual(contract.ConditionalOrderSupported, tc.wantSupported) {
					t.Fatalf("conditionalOrderSupported = %v, want %v", contract.ConditionalOrderSupported, tc.wantSupported)
				}
				if !reflect.DeepEqual(contract.AvailableConditionalOrderTypes, tc.wantTypes) {
					t.Fatalf("availableConditionalOrderTypes = %#v, want %#v", contract.AvailableConditionalOrderTypes, tc.wantTypes)
				}

				encoded, err := json.Marshal(contract)
				if err != nil {
					t.Fatal(err)
				}
				var wire map[string]json.RawMessage
				if err := json.Unmarshal(encoded, &wire); err != nil {
					t.Fatal(err)
				}
				if string(wire["contractId"]) != "9007199254740993" {
					t.Fatalf("contractId serialization changed: %s", encoded)
				}
				if tc.wantSupported == nil {
					if _, present := wire["conditionalOrderSupported"]; present {
						t.Fatalf("nil support should be omitted: %s", encoded)
					}
				} else {
					var supported bool
					if err := json.Unmarshal(wire["conditionalOrderSupported"], &supported); err != nil {
						t.Fatal(err)
					}
					if supported != *tc.wantSupported {
						t.Fatalf("explicit support value changed: %s", encoded)
					}
				}
				// Keep the existing omitempty style: empty slices are preserved on
				// decoding but omitted on encoding, just like other slice fields.
				if len(tc.wantTypes) == 0 {
					if _, present := wire["availableConditionalOrderTypes"]; present {
						t.Fatalf("empty types should follow omitempty: %s", encoded)
					}
				} else {
					var types []string
					if err := json.Unmarshal(wire["availableConditionalOrderTypes"], &types); err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(types, tc.wantTypes) {
						t.Fatalf("wire strings changed: %s", encoded)
					}
				}
			}

			t.Run("single", func(t *testing.T) {
				var contract Contract
				if err := json.Unmarshal([]byte(payload), &contract); err != nil {
					t.Fatal(err)
				}
				check(t, contract)
			})
			t.Run("list", func(t *testing.T) {
				var contracts []Contract
				if err := json.Unmarshal([]byte("["+payload+","+payload+"]"), &contracts); err != nil {
					t.Fatal(err)
				}
				if len(contracts) != 2 {
					t.Fatalf("expected two contracts, got %d", len(contracts))
				}
				for _, contract := range contracts {
					check(t, contract)
				}
			})
			t.Run("items_response", func(t *testing.T) {
				var response struct {
					Items []Contract `json:"items"`
				}
				if err := json.Unmarshal([]byte(`{"items":[`+payload+","+payload+`],"nextPage":null}`), &response); err != nil {
					t.Fatal(err)
				}
				if len(response.Items) != 2 {
					t.Fatalf("expected two response items, got %d", len(response.Items))
				}
				for _, contract := range response.Items {
					check(t, contract)
				}
			})
		})
	}
}
