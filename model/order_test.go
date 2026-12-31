package model

import (
	"encoding/json"
	"reflect"
	"testing"

	"pgregory.net/rapid"
)

// === Order (响应模型) 测试 ===

func TestOrderRequestJSONKeepsOrdinaryOutsideRthDefaults(t *testing.T) {
	for _, tt := range []struct {
		name  string
		order OrderRequest
		want  string
	}{
		{"zero", OrderRequest{}, `{}`},
		{"literal_false", OrderRequest{OutsideRth: false}, `{}`},
		{"literal_true", OrderRequest{OutsideRth: true}, `{"outside_rth":true}`},
		{"literal_moo", OrderRequest{OrderType: "MOO", TradingSessionType: "RTH"}, `{"order_type":"MOO","trading_session_type":"RTH"}`},
		{"literal_moc", OrderRequest{OrderType: "MOC", TradingSessionType: "RTH"}, `{"order_type":"MOC","trading_session_type":"RTH"}`},
		{"market", MarketOrder("test_account", "AAPL", "STK", "BUY", 100), `{"account":"test_account","action":"BUY","order_type":"MKT","total_quantity":100,"time_in_force":"DAY","symbol":"AAPL","sec_type":"STK"}`},
		{"limit", LimitOrder("test_account", "AAPL", "STK", "BUY", 100, 99), `{"account":"test_account","action":"BUY","order_type":"LMT","total_quantity":100,"limit_price":99,"time_in_force":"DAY","symbol":"AAPL","sec_type":"STK"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.order)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != tt.want {
				t.Fatalf("ordinary JSON changed: %s, want %s", data, tt.want)
			}
		})
	}
}

func TestOrderConditionsFromAPIJSON(t *testing.T) {
	apiJSON := `{"id":42,"symbol":"AAPL","status":"UNKNOWN_STATUS","tradingSessionType":"RTH","triggerCount":2,"conditions":[
		{"id":1,"type":"PRICE","value":"100.0000","operator":"GE","conjunction":"OR","contractId":9223372036854770000,"tradingSessionType":"FULL","contractInfo":{
			"secType":"OPT","symbol":"TSLA","expiry":"20261218","strike":"100.0000","market":"US","right":"CALL","contractMajorDescription":"特斯拉期权","contractExtraDescription":""}},
		{"id":2,"type":"ASK_PRICE","value":"200.0000","operator":"LE","contractId":2147483648,"tradingSessionType":"OVERNIGHT","contractInfo":{"symbol":"MSFT","expiry":null,"strike":"","unknown":"ignored"}},
		{"id":2,"type":"BID_PRICE","value":"300.0000","operator":"NE","contractInfo":null}
	]}`
	var order Order
	if err := json.Unmarshal([]byte(apiJSON), &order); err != nil {
		t.Fatal(err)
	}
	if order.Status != "UNKNOWN_STATUS" || order.TradingSessionType != "RTH" || len(order.Conditions) != 3 {
		t.Fatalf("unexpected order: %+v", order)
	}
	if order.TriggerCount == nil || *order.TriggerCount != 2 {
		t.Fatalf("triggerCount lost: %+v", order.TriggerCount)
	}
	for i, want := range []int{1, 2, 2} {
		if order.Conditions[i].ID == nil || *order.Conditions[i].ID != want {
			t.Errorf("group %d lost: %+v", i, order.Conditions[i])
		}
	}
	first := order.Conditions[0]
	if first.ContractID == nil || *first.ContractID != 9223372036854770000 || first.Value != "100.0000" || first.TradingSessionType != "FULL" {
		t.Fatalf("condition fields lost: %+v", first)
	}
	info := first.ContractInfo
	if info == nil {
		t.Fatal("contractInfo lost")
	}
	for _, field := range []struct {
		value *string
		want  string
	}{
		{info.SecType, "OPT"}, {info.Symbol, "TSLA"}, {info.Expiry, "20261218"}, {info.Strike, "100.0000"},
		{info.Market, "US"}, {info.Right, "CALL"}, {info.ContractMajorDescription, "特斯拉期权"}, {info.ContractExtraDescription, ""},
	} {
		if field.value == nil || *field.value != field.want {
			t.Errorf("contractInfo value = %v, want %q", field.value, field.want)
		}
	}
	second := order.Conditions[1].ContractInfo
	if second == nil || second.Expiry != nil || second.SecType != nil || second.Strike == nil || *second.Strike != "" {
		t.Fatalf("partial/null/empty fields lost: %+v", second)
	}
	if order.Conditions[2].ContractInfo != nil {
		t.Fatal("null contractInfo should remain nil")
	}

	encoded, err := json.Marshal(order)
	if err != nil {
		t.Fatal(err)
	}
	var roundTrip Order
	if err := json.Unmarshal(encoded, &roundTrip); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(order, roundTrip) {
		t.Fatalf("response round-trip differs: %s", encoded)
	}
	var wire struct {
		Conditions []map[string]json.RawMessage `json:"conditions"`
	}
	if err := json.Unmarshal(encoded, &wire); err != nil {
		t.Fatal(err)
	}
	var contractInfo map[string]json.RawMessage
	if err := json.Unmarshal(wire.Conditions[0]["contractInfo"], &contractInfo); err != nil {
		t.Fatal(err)
	}
	if len(contractInfo) != 8 || string(contractInfo["contractExtraDescription"]) != `""` {
		t.Fatalf("all eight fields, including empty string, must survive: %s", encoded)
	}
}

func TestOrderConditionMissingValues(t *testing.T) {
	for _, raw := range []string{
		`{}`, `{"conditions":null}`, `{"conditions":[]}`,
		`{"conditions":[{}]}`, `{"conditions":[{"id":null,"contractId":null,"contractInfo":null}]}`,
		`{"conditions":[{"contractInfo":{}}]}`,
	} {
		t.Run(raw, func(t *testing.T) {
			var order Order
			if err := json.Unmarshal([]byte(raw), &order); err != nil {
				t.Fatal(err)
			}
			for _, condition := range order.Conditions {
				if condition.ID != nil || condition.ContractID != nil {
					t.Fatalf("missing ID fabricated: %+v", condition)
				}
				if condition.ContractInfo != nil && !reflect.DeepEqual(*condition.ContractInfo, ConditionContractInfo{}) {
					t.Fatalf("missing strings fabricated: %+v", condition.ContractInfo)
				}
			}
		})
	}
}

func TestOrderConditionRequestOptionalFields(t *testing.T) {
	var condition OrderConditionRequest
	if err := json.Unmarshal([]byte(`{"id":null,"contract_id":null,"contractInfo":{"symbol":"TSLA"}}`), &condition); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(condition)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "{}" {
		t.Fatalf("null IDs/response fields leaked: %s", data)
	}
	zero := 0
	contractID := int64(0)
	condition.ID, condition.ContractID = &zero, &contractID
	data, err = json.Marshal(condition)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"id":0,"contract_id":0}` {
		t.Fatalf("explicit zero lost: %s", data)
	}
}

// 测试 Order JSON round-trip（响应模型:camelCase)
func TestOrderJSONRoundTrip(t *testing.T) {
	original := Order{
		Account:       "U123456",
		ID:            1001,
		OrderId:       2001,
		Action:        "BUY",
		OrderType:     string(OrderTypeLMT),
		TotalQuantity: 100,
		LimitPrice:    150.50,
		Status:        string(OrderStatusSubmitted),
		TimeInForce:   string(TimeInForceDAY),
		OutsideRth:    true,
		Symbol:        "AAPL",
		SecType:       string(SecTypeSTK),
		Market:        "US",
		Currency:      "USD",
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("序列化失败: %v", err)
	}

	var decoded Order
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("反序列化失败: %v", err)
	}

	if !reflect.DeepEqual(decoded, original) {
		t.Errorf("round-trip 不一致:\n原始: %+v\n解码: %+v", original, decoded)
	}
}

// 测试 Order JSON 字段名为 camelCase（响应模型）
func TestOrderJSONFieldNames(t *testing.T) {
	o := Order{
		Account:         "U123456",
		ID:              1001,
		OrderId:         2001,
		Action:          "BUY",
		OrderType:       "LMT",
		TotalQuantity:   100,
		LimitPrice:      150.50,
		AuxPrice:        145.00,
		TrailingPercent: 5.0,
		Status:          "Submitted",
		FilledQuantity:  50,
		AvgFillPrice:    150.25,
		TimeInForce:     "DAY",
		OutsideRth:      true,
		Symbol:          "AAPL",
		SecType:         "STK",
		Market:          "US",
		Currency:        "USD",
		Expiry:          "20250620",
		Strike:          "150.0",
		Right:           "CALL",
	}

	data, err := json.Marshal(o)
	if err != nil {
		t.Fatalf("序列化失败: %v", err)
	}

	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("解析为 map 失败: %v", err)
	}

	expectedFields := []string{
		"account", "id", "orderId", "action", "orderType",
		"totalQuantity", "limitPrice", "auxPrice", "trailingPercent",
		"status", "filledQuantity", "avgFillPrice", "timeInForce",
		"outsideRth", "symbol", "secType", "market", "currency",
		"expiry", "strike", "right",
	}
	for _, field := range expectedFields {
		if _, ok := m[field]; !ok {
			t.Errorf("响应模型缺少 camelCase 字段 %q, JSON: %s", field, string(data))
		}
	}

	// 响应模型不应出现 snake_case
	forbiddenFields := []string{"order_id", "order_type", "limit_price", "total_quantity", "time_in_force", "outside_rth", "sec_type", "putCall", "put_call"}
	for _, field := range forbiddenFields {
		if _, ok := m[field]; ok {
			t.Errorf("响应模型不应存在字段 %q", field)
		}
	}
}

// 测试 Order 含 OrderLeg 和 AlgoParams 的 round-trip（响应模型）
func TestOrderWithLegsAndAlgoRoundTrip(t *testing.T) {
	original := Order{
		Account:       "U123456",
		Action:        "BUY",
		OrderType:     "LMT",
		TotalQuantity: 100,
		LimitPrice:    150.50,
		TimeInForce:   "DAY",
		Symbol:        "AAPL",
		SecType:       "STK",
		OrderLegs: []OrderLeg{
			{LegType: "PROFIT", Price: 160.0, TimeInForce: "GTC"},
			{LegType: "LOSS", Price: 140.0, TimeInForce: "GTC"},
		},
		AlgoParams: &AlgoParams{
			AlgoStrategy:      "TWAP",
			StartTime:         "09:30:00",
			EndTime:           "16:00:00",
			ParticipationRate: 0.1,
		},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("序列化失败: %v", err)
	}

	var decoded Order
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("反序列化失败: %v", err)
	}

	if !reflect.DeepEqual(decoded, original) {
		t.Errorf("round-trip 不一致:\n原始: %+v\n解码: %+v", original, decoded)
	}
}

// 测试从服务端返回的 camelCase JSON 反序列化到 Order
func TestOrderFromAPIJSON(t *testing.T) {
	apiJSON := `{
		"account": "U123456",
		"id": 5001,
		"orderId": 6001,
		"action": "SELL",
		"orderType": "MKT",
		"totalQuantity": 50,
		"status": "Filled",
		"filledQuantity": 50,
		"avgFillPrice": 155.30,
		"timeInForce": "DAY",
		"outsideRth": false,
		"symbol": "TSLA",
		"secType": "STK",
		"market": "US",
		"right": "PUT",
		"commission": 1.99,
		"realizedPnl": 100.50,
		"name": "Tesla Inc",
		"identifier": "TSLA",
		"source": "openapi",
		"userMark": "test001"
	}`

	var o Order
	if err := json.Unmarshal([]byte(apiJSON), &o); err != nil {
		t.Fatalf("反序列化 API JSON 失败: %v", err)
	}

	if o.Account != "U123456" {
		t.Errorf("Account = %q, want U123456", o.Account)
	}
	if o.ID != 5001 {
		t.Errorf("ID = %d, want 5001", o.ID)
	}
	if o.TotalQuantity != 50 {
		t.Errorf("TotalQuantity = %d, want 50", o.TotalQuantity)
	}
	if o.FilledQuantity != 50 {
		t.Errorf("FilledQuantity = %d, want 50", o.FilledQuantity)
	}
	if o.AvgFillPrice != 155.30 {
		t.Errorf("AvgFillPrice = %f, want 155.30", o.AvgFillPrice)
	}
	if o.Right != "PUT" {
		t.Errorf("Right = %q, want PUT", o.Right)
	}
	if o.Commission != 1.99 {
		t.Errorf("Commission = %f, want 1.99", o.Commission)
	}
	if o.Name != "Tesla Inc" {
		t.Errorf("Name = %q, want Tesla Inc", o.Name)
	}
}

// Property 测试: Order round-trip
func TestOrderJSONRoundTripProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		original := Order{
			Account:         rapid.StringMatching(`[A-Z][0-9]{6}`).Draw(t, "account"),
			ID:              rapid.Int64Range(0, 999999).Draw(t, "id"),
			OrderId:         rapid.Int64Range(0, 999999).Draw(t, "orderId"),
			Action:          rapid.SampledFrom([]string{"BUY", "SELL"}).Draw(t, "action"),
			OrderType:       rapid.SampledFrom([]string{"MKT", "LMT", "STP", "STP_LMT", "TRAIL"}).Draw(t, "orderType"),
			TotalQuantity:   rapid.Int64Range(1, 10000).Draw(t, "totalQuantity"),
			LimitPrice:      rapid.Float64Range(0, 10000).Draw(t, "limitPrice"),
			AuxPrice:        rapid.Float64Range(0, 10000).Draw(t, "auxPrice"),
			TrailingPercent: rapid.Float64Range(0, 100).Draw(t, "trailingPercent"),
			Status:          rapid.SampledFrom([]string{"PendingNew", "Submitted", "Filled", "Cancelled"}).Draw(t, "status"),
			FilledQuantity:  rapid.Int64Range(0, 10000).Draw(t, "filledQuantity"),
			AvgFillPrice:    rapid.Float64Range(0, 10000).Draw(t, "avgFillPrice"),
			TimeInForce:     rapid.SampledFrom([]string{"DAY", "GTC", "OPG"}).Draw(t, "timeInForce"),
			OutsideRth:      rapid.Bool().Draw(t, "outsideRth"),
			Symbol:          rapid.StringMatching(`[A-Z]{1,5}`).Draw(t, "symbol"),
			SecType:         rapid.SampledFrom([]string{"STK", "OPT", "FUT"}).Draw(t, "secType"),
			Market:          rapid.SampledFrom([]string{"US", "HK", "CN", "SG"}).Draw(t, "market"),
			Currency:        rapid.SampledFrom([]string{"USD", "HKD", "CNH", "SGD"}).Draw(t, "currency"),
		}

		data, err := json.Marshal(original)
		if err != nil {
			t.Fatalf("序列化失败: %v", err)
		}

		var decoded Order
		if err := json.Unmarshal(data, &decoded); err != nil {
			t.Fatalf("反序列化失败: %v", err)
		}

		if !reflect.DeepEqual(decoded, original) {
			t.Errorf("round-trip 不一致:\n原始: %+v\n解码: %+v", original, decoded)
		}

		var m map[string]interface{}
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatalf("解析为 map 失败: %v", err)
		}

		if _, ok := m["putCall"]; ok {
			t.Error("JSON 中不应出现 putCall 字段")
		}
		if _, ok := m["orderType"]; !ok {
			t.Error("JSON 中应包含 orderType 字段")
		}
	})
}

// === OrderRequest (请求模型) 测试 ===

// 测试 OrderRequest JSON 字段名为 snake_case（请求模型）
func TestOrderRequestJSONFieldNames(t *testing.T) {
	req := OrderRequest{
		Account:         "U123456",
		ID:              1001,
		OrderId:         2001,
		Action:          "BUY",
		OrderType:       "LMT",
		TotalQuantity:   100,
		LimitPrice:      150.50,
		AuxPrice:        145.00,
		TrailingPercent: 5.0,
		TimeInForce:     "DAY",
		OutsideRth:      true,
		Symbol:          "AAPL",
		SecType:         "STK",
		Market:          "US",
		Currency:        "USD",
		Expiry:          "20250620",
		Strike:          "150.0",
		Right:           "CALL",
		UserMark:        "test001",
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("序列化失败: %v", err)
	}

	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("解析为 map 失败: %v", err)
	}

	// 请求模型必须为 snake_case
	expectedFields := []string{
		"account", "id", "order_id", "action", "order_type",
		"total_quantity", "limit_price", "aux_price", "trailing_percent",
		"time_in_force", "outside_rth", "symbol", "sec_type",
		"market", "currency", "expiry", "strike", "right", "user_mark",
	}
	for _, field := range expectedFields {
		if _, ok := m[field]; !ok {
			t.Errorf("请求模型缺少 snake_case 字段 %q, JSON: %s", field, string(data))
		}
	}

	// 请求模型不应出现 camelCase
	forbiddenFields := []string{"orderId", "orderType", "limitPrice", "totalQuantity", "timeInForce", "outsideRth", "secType", "userMark", "auxPrice"}
	for _, field := range forbiddenFields {
		if _, ok := m[field]; ok {
			t.Errorf("请求模型不应存在 camelCase 字段 %q", field)
		}
	}
}

// 测试 OrderRequest 含 OrderLeg 和 AlgoParams 嵌套字段名
func TestOrderRequestWithLegsAndAlgoFieldNames(t *testing.T) {
	req := OrderRequest{
		Account:       "U123456",
		Action:        "BUY",
		OrderType:     "LMT",
		TotalQuantity: 100,
		LimitPrice:    150.50,
		TimeInForce:   "DAY",
		Symbol:        "AAPL",
		SecType:       "STK",
		OrderLegs: []OrderLegRequest{
			{LegType: "PROFIT", Price: 160.0, TimeInForce: "GTC"},
		},
		AlgoStrategy: "TWAP",
		AlgoParams: &AlgoParamsRequest{
			StartTime:         1700000000000,
			EndTime:           1700003600000,
			ParticipationRate: 0.1,
		},
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("序列化失败: %v", err)
	}

	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("解析为 map 失败: %v", err)
	}

	// order_legs / algo_params / algo_strategy 顶层键
	if _, ok := m["order_legs"]; !ok {
		t.Errorf("缺少 order_legs 字段, JSON: %s", string(data))
	}
	if _, ok := m["algo_params"]; !ok {
		t.Errorf("缺少 algo_params 字段, JSON: %s", string(data))
	}
	if v, ok := m["algo_strategy"]; !ok || v != "TWAP" {
		t.Errorf("algo_strategy 应为 TWAP,实际 %v (JSON: %s)", v, string(data))
	}

	// OrderLegRequest 内字段
	legs, _ := m["order_legs"].([]interface{})
	if len(legs) == 0 {
		t.Fatal("order_legs 为空")
	}
	leg, _ := legs[0].(map[string]interface{})
	if _, ok := leg["leg_type"]; !ok {
		t.Errorf("order_legs[0] 缺少 leg_type 字段: %+v", leg)
	}
	if _, ok := leg["time_in_force"]; !ok {
		t.Errorf("order_legs[0] 缺少 time_in_force 字段: %+v", leg)
	}

	// AlgoParamsRequest 现在序列化成 [{tag, value}, ...] 数组 —— 网关期望的形状。
	algoArr, ok := m["algo_params"].([]interface{})
	if !ok {
		t.Fatalf("algo_params 应为数组,实际 %T: %+v", m["algo_params"], m["algo_params"])
	}
	tagsSeen := map[string]interface{}{}
	for _, entry := range algoArr {
		e, _ := entry.(map[string]interface{})
		if tag, ok := e["tag"].(string); ok {
			tagsSeen[tag] = e["value"]
		}
	}
	expectedTags := []string{"start_time", "end_time", "participation_rate"}
	for _, tag := range expectedTags {
		if _, ok := tagsSeen[tag]; !ok {
			t.Errorf("algo_params 数组缺少 tag=%q: %+v", tag, algoArr)
		}
	}
	// AlgoStrategy 不应在 algo_params 里 —— 它是顶层字段。
	if _, exists := tagsSeen["algo_strategy"]; exists {
		t.Errorf("algo_params 不应包含 algo_strategy tag(它属于 OrderRequest 顶层): %+v", algoArr)
	}
}
