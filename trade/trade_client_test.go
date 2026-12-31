package trade

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"github.com/tigerfintech/openapi-go-sdk/client"
	"github.com/tigerfintech/openapi-go-sdk/config"
	"github.com/tigerfintech/openapi-go-sdk/model"
	"time"
)

// mustGenerateKeyPEM 生成测试用 PKCS#1 PEM 格式私钥
func mustGenerateKeyPEM() string {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic("生成 RSA 密钥对失败: " + err.Error())
	}
	privDER := x509.MarshalPKCS1PrivateKey(privateKey)
	privPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privDER,
	})
	return string(privPEM)
}

var cachedTestPrivateKey = mustGenerateKeyPEM()

// mockServer 创建一个 mock HTTP 服务器，返回指定的 data
func mockServer(t *testing.T, data interface{}) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dataBytes, _ := json.Marshal(data)
		resp := map[string]interface{}{
			"code":      0,
			"message":   "success",
			"data":      json.RawMessage(dataBytes),
			"timestamp": 1700000000,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
}

// mockErrorServer 创建一个返回错误的 mock HTTP 服务器
func mockErrorServer(t *testing.T, code int, message string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"code":      code,
			"message":   message,
			"timestamp": 1700000000,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
}

func newTestTradeClient(serverURL string) *TradeClient {
	cfg := &config.ClientConfig{
		TigerID:    "test_tiger_id",
		PrivateKey: cachedTestPrivateKey,
		Account:    "test_account",
		Language:   "zh_CN",
		Timeout:    5 * time.Second,
		ServerURL:  serverURL,
	}
	httpClient := client.NewHttpClient(cfg)
	return NewTradeClient(httpClient, "test_account")
}

func TestOcaMemberConditionsSerializeIndependently(t *testing.T) {
	triggerCount := 1
	parentCondition := model.OrderConditionRequest{ID: intPtr(99), Type: "PRICE", Value: "1", Operator: "GE"}
	memberCondition := model.OrderConditionRequest{ID: intPtr(1), Type: "PRICE", Value: "999999.0000", Operator: "GT"}
	request := model.OrderRequest{
		Conditions:  []model.OrderConditionRequest{parentCondition},
		OcaOrders: []*model.OrderRequest{
			{Conditions: []model.OrderConditionRequest{memberCondition}, TriggerCount: &triggerCount},
			{},
		},
	}

	wire, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal OCA request: %v", err)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(wire, &body); err != nil {
		t.Fatalf("decode OCA request: %v", err)
	}
	if _, ok := body["conditions"]; !ok {
		t.Fatal("explicit outer conditions should remain on the outer request")
	}
	var members []map[string]json.RawMessage
	if err := json.Unmarshal(body["oca_orders"], &members); err != nil {
		t.Fatalf("decode OCA members: %v", err)
	}
	if _, ok := members[0]["conditions"]; !ok {
		t.Fatal("first OCA member conditions missing")
	}
	if _, ok := members[0]["trigger_count"]; !ok {
		t.Fatal("first OCA member trigger_count missing")
	}
	if _, ok := members[1]["conditions"]; ok {
		t.Fatal("second OCA member unexpectedly inherited conditions")
	}
	if _, ok := members[1]["trigger_count"]; ok {
		t.Fatal("second OCA member unexpectedly inherited trigger_count")
	}
}

func intPtr(value int) *int { return &value }

// === 15.1 合约查询测试 ===

func TestGetContract(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"items": []map[string]interface{}{
			{"symbol": "AAPL", "secType": "STK"},
		},
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	data, err := tc.Contract("AAPL", "STK")
	if err != nil {
		t.Fatalf("GetContract 失败: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("GetContract 返回空")
	}
}

func TestGetContract3(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"symbol": "AAPL", "secType": "STK",
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	data, err := tc.Contract3("AAPL", "STK")
	if err != nil {
		t.Fatalf("GetContract3 失败: %v", err)
	}
	if data == nil {
		t.Fatal("GetContract3 返回 nil")
	}
	if data.Symbol != "AAPL" {
		t.Fatalf("GetContract3 symbol 期望 AAPL, 实际 %s", data.Symbol)
	}
}

func TestGetContracts(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"items": []map[string]interface{}{
			{"symbol": "AAPL", "secType": "STK"},
			{"symbol": "GOOG", "secType": "STK"},
		},
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	data, err := tc.Contracts([]string{"AAPL", "GOOG"}, "STK")
	if err != nil {
		t.Fatalf("GetContracts 失败: %v", err)
	}
	if len(data) != 2 {
		t.Fatalf("GetContracts 期望返回 2 条,实际 %d", len(data))
	}
}

func TestGetQuoteContract(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"symbol":  "AAPL",
		"secType": "OPT",
		"items":   []map[string]interface{}{{"symbol": "AAPL", "secType": "OPT"}},
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	data, err := tc.QuoteContract("AAPL", "OPT", "20260619")
	if err != nil {
		t.Fatalf("GetQuoteContract 失败: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("GetQuoteContract 返回空")
	}
}

// === 15.3 订单操作测试 ===

func TestPlaceOrder(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"id": 12345, "orderId": 1,
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	order := model.OrderRequest{
		Symbol:        "AAPL",
		SecType:       "STK",
		Action:        "BUY",
		OrderType:     "LMT",
		TotalQuantity: 100,
		LimitPrice:    150.0,
		TimeInForce:   "DAY",
	}
	data, err := tc.PlaceOrder(order)
	if err != nil {
		t.Fatalf("PlaceOrder 失败: %v", err)
	}
	if data == nil {
		t.Fatal("PlaceOrder 返回 nil data")
	}
}

func TestPreviewOrder(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"estimatedCommission": 1.5,
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	order := model.OrderRequest{
		Symbol:        "AAPL",
		SecType:       "STK",
		Action:        "BUY",
		OrderType:     "MKT",
		TotalQuantity: 100,
	}
	data, err := tc.PreviewOrder(order)
	if err != nil {
		t.Fatalf("PreviewOrder 失败: %v", err)
	}
	if data == nil {
		t.Fatal("PreviewOrder 返回 nil data")
	}
}

func TestModifyOrder(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"id": 12345,
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	order := model.OrderRequest{
		OrderType:     "LMT",
		TotalQuantity: 200,
		LimitPrice:    155.0,
	}
	data, err := tc.ModifyOrder(12345, order)
	if err != nil {
		t.Fatalf("ModifyOrder 失败: %v", err)
	}
	if data == nil {
		t.Fatal("ModifyOrder 返回 nil data")
	}
}

func TestCancelOrder(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"id": 12345,
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	data, err := tc.CancelOrder(12345)
	if err != nil {
		t.Fatalf("CancelOrder 失败: %v", err)
	}
	if data == nil {
		t.Fatal("CancelOrder 返回 nil data")
	}
}

// === 15.5 订单查询测试 ===

func TestGetOrders(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"items": []map[string]interface{}{
			{"id": 1, "symbol": "AAPL"},
		},
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	data, err := tc.Orders(model.OrdersRequest{})
	if err != nil {
		t.Fatalf("GetOrders 失败: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("GetOrders 返回空")
	}
}

func TestGetActiveOrders(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"items": []map[string]interface{}{
			{"id": 1, "status": "Submitted"},
		},
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	data, err := tc.ActiveOrders(model.OrdersRequest{})
	if err != nil {
		t.Fatalf("GetActiveOrders 失败: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("GetActiveOrders 返回空")
	}
}

func TestGetInactiveOrders(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"items": []map[string]interface{}{
			{"id": 1, "status": "Cancelled"},
		},
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	data, err := tc.InactiveOrders(model.OrdersRequest{})
	if err != nil {
		t.Fatalf("GetInactiveOrders 失败: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("GetInactiveOrders 返回空")
	}
}

func TestGetFilledOrders(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"items": []map[string]interface{}{
			{"id": 1, "status": "Filled"},
		},
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	data, err := tc.FilledOrders(model.OrdersRequest{StartDate: 0, EndDate: 0})
	if err != nil {
		t.Fatalf("GetFilledOrders 失败: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("GetFilledOrders 返回空")
	}
}

// === 15.7 持仓和资产查询测试 ===

func TestGetPositions(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"items": []map[string]interface{}{
			{"symbol": "AAPL", "position": 100},
		},
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	data, err := tc.Positions(model.PositionsRequest{})
	if err != nil {
		t.Fatalf("GetPositions 失败: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("GetPositions 返回空")
	}
}

func TestGetAssets(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"items": []map[string]interface{}{
			{"netLiquidation": 100000.0},
		},
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	data, err := tc.Assets(model.AssetsRequest{})
	if err != nil {
		t.Fatalf("GetAssets 失败: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("GetAssets 返回空")
	}
}

func TestGetPrimeAssets(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"accountId":      "U123456",
		"netLiquidation": 200000.0,
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	data, err := tc.PrimeAssets(model.AssetsRequest{})
	if err != nil {
		t.Fatalf("GetPrimeAssets 失败: %v", err)
	}
	if data == nil {
		t.Fatal("GetPrimeAssets 返回 nil")
	}
}

func TestGetOrderTransactions(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"items": []map[string]interface{}{
			{"id": 12345, "filledQuantity": 50},
		},
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	data, err := tc.OrderTransactions(model.OrderTransactionsRequest{OrderId: 12345, Symbol: "AAPL", SecType: "STK"})
	if err != nil {
		t.Fatalf("GetOrderTransactions 失败: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("GetOrderTransactions 返回空")
	}
}

func TestGetOrder(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"id":     12345,
		"symbol": "AAPL",
		"status": "Filled",
	})
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	data, err := tc.GetOrder(model.GetOrderRequest{Id: 12345})
	if err != nil {
		t.Fatalf("GetOrder 失败: %v", err)
	}
	if data == nil || data.ID != 12345 {
		t.Fatalf("GetOrder 返回异常: %+v", data)
	}
}

// === 错误处理测试 ===

func TestTradeClientApiError(t *testing.T) {
	server := mockErrorServer(t, 1100, "交易操作失败")
	defer server.Close()

	tc := newTestTradeClient(server.URL)
	_, err := tc.Orders(model.OrdersRequest{})
	if err == nil {
		t.Fatal("期望返回错误，但返回了 nil")
	}
}

func TestNewTradeClientFromConfig(t *testing.T) {
	server := mockServer(t, map[string]interface{}{
		"items": []map[string]interface{}{{"symbol": "AAPL", "secType": "STK"}},
	})
	defer server.Close()

	cfg := &config.ClientConfig{
		TigerID:    "test_tiger_id",
		PrivateKey: cachedTestPrivateKey,
		Account:    "test_account",
		Language:   "zh_CN",
		Timeout:    5 * time.Second,
		ServerURL:  server.URL,
	}
	tc := NewTradeClientFromConfig(cfg)
	if tc == nil {
		t.Fatal("NewTradeClientFromConfig 返回 nil")
	}
	data, err := tc.Contract("AAPL", "STK")
	if err != nil {
		t.Fatalf("NewTradeClientFromConfig 创建的客户端调用失败: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("期望有合约数据，但返回空")
	}
}

type capturedTradeRequest struct {
	method string
	biz    map[string]json.RawMessage
}

// 捕获 HttpClient 实际发送的 JSON envelope，再解开 biz_content。
func captureTradeServer(t *testing.T, data interface{}) (*httptest.Server, <-chan capturedTradeRequest) {
	t.Helper()
	requests := make(chan capturedTradeRequest, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var envelope map[string]string
		if err := json.NewDecoder(r.Body).Decode(&envelope); err != nil {
			t.Error(err)
			http.Error(w, "invalid envelope", http.StatusBadRequest)
			return
		}
		var biz map[string]json.RawMessage
		if err := json.Unmarshal([]byte(envelope["biz_content"]), &biz); err != nil {
			t.Error(err)
			http.Error(w, "invalid biz_content", http.StatusBadRequest)
			return
		}
		requests <- capturedTradeRequest{envelope["method"], biz}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{"code": 0, "data": data}); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	return server, requests
}

func assertTradeWireValue(t *testing.T, biz map[string]json.RawMessage, key, want string) {
	t.Helper()
	if string(biz[key]) != want {
		t.Errorf("%s = %s, want %s", key, biz[key], want)
	}
}

func TestConditionalOrderWire(t *testing.T) {
	group1, group2, count, scale := 1, 2, 4, 0
	contractID := int64(9223372036854770000)
	order := model.LimitOrder("caller_account", "AAPL", "STK", "BUY", 100, 99)
	order.TradingSessionType = "RTH"
	order.TotalQuantityScale = &scale
	order.Source = "caller_source"
	order.Conditions = []model.OrderConditionRequest{
		{ID: &group1, Type: "PRICE", Value: "100.0000", Operator: "GE", Conjunction: "OR", ContractID: &contractID, TradingSessionType: "FULL"},
		{ID: &group2, Type: "ASK_PRICE", Value: "200.0000", Operator: "LE", ContractID: &contractID, TradingSessionType: "OVERNIGHT"},
		{ID: &group2, Type: "BID_PRICE", Value: "300.0000", Operator: "NE", Conjunction: "AND", ContractID: &contractID, TradingSessionType: "RTH"},
	}
	for _, method := range []string{"place_order", "preview_order", "modify_order"} {
		t.Run(method, func(t *testing.T) {
			server, requests := captureTradeServer(t, map[string]interface{}{"id": int64(4300000000), "isPass": true})
			tc := newTestTradeClient(server.URL)
			tc.SetSecretKey("client_secret")
			order := order
			if method != "modify_order" {
				order.TriggerCount = &count
			}
			original := order
			var err error
			switch method {
			case "place_order":
				_, err = tc.PlaceOrder(order)
			case "preview_order":
				_, err = tc.PreviewOrder(order)
			case "modify_order":
				var result *model.OrderIDResult
				result, err = tc.ModifyOrder(4300000000, order)
				if err == nil && result.ID != 4300000000 {
					t.Errorf("ID receipt changed: %+v", result)
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(order, original) {
				t.Fatal("client mutated caller's request")
			}
			captured := <-requests
			if captured.method != method {
				t.Errorf("method = %s, want %s", captured.method, method)
			}
			for key, want := range map[string]string{
				"account": `"test_account"`, "secret_key": `"client_secret"`, "order_type": `"LMT"`,
				"limit_price": "99", "total_quantity_scale": "0", "trading_session_type": `"RTH"`,
				"source": `"caller_source"`,
			} {
				assertTradeWireValue(t, captured.biz, key, want)
			}
			if method == "modify_order" {
				assertTradeWireValue(t, captured.biz, "id", "4300000000")
				if _, ok := captured.biz["trigger_count"]; ok {
					t.Error("modify request unexpectedly contains trigger_count")
				}
			} else {
				assertTradeWireValue(t, captured.biz, "trigger_count", "4")
			}
			logCapturedOrderWire(t, captured, order)
			var conditions []map[string]json.RawMessage
			if err := json.Unmarshal(captured.biz["conditions"], &conditions); err != nil {
				t.Fatal(err)
			}
			if len(conditions) != 3 {
				t.Fatalf("conditions = %d, want 3", len(conditions))
			}
			for i, wantID := range []string{"1", "2", "2"} {
				wantLen := 7
				if i == 1 {
					wantLen = 6
				}
				if len(conditions[i]) != wantLen {
					t.Errorf("condition %d has unexpected fields: %v", i, conditions[i])
				}
				for key, want := range map[string]string{
					"id": wantID, "type": []string{`"PRICE"`, `"ASK_PRICE"`, `"BID_PRICE"`}[i],
					"value":    []string{`"100.0000"`, `"200.0000"`, `"300.0000"`}[i],
					"operator": []string{`"GE"`, `"LE"`, `"NE"`}[i], "contract_id": "9223372036854770000",
					"trading_session_type": []string{`"FULL"`, `"OVERNIGHT"`, `"RTH"`}[i],
				} {
					assertTradeWireValue(t, conditions[i], key, want)
				}
				if i == 1 {
					if _, ok := conditions[i]["conjunction"]; ok {
						t.Error("absent conjunction should stay absent")
					}
				} else {
					assertTradeWireValue(t, conditions[i], "conjunction", []string{`"OR"`, "", `"AND"`}[i])
				}
			}
		})
	}
}

func TestAuctionOrderWire(t *testing.T) {
	for _, factory := range []struct {
		name  string
		build func(string, string, string, string, int64) model.OrderRequest
	}{
		{"MOO", model.MOOOrder}, {"MOC", model.MOCOrder},
	} {
		for _, method := range []string{"place_order", "preview_order"} {
			t.Run(factory.name+"/"+method, func(t *testing.T) {
				server, requests := captureTradeServer(t, map[string]interface{}{"id": 42, "isPass": true})
				tc := newTestTradeClient(server.URL)
				order := factory.build("", "AAPL", "STK", "BUY", 100)
				var err error
				if method == "place_order" {
					_, err = tc.PlaceOrder(order)
				} else {
					_, err = tc.PreviewOrder(order)
				}
				if err != nil {
					t.Fatal(err)
				}
				captured := <-requests
				if captured.method != method {
					t.Errorf("method = %s, want %s", captured.method, method)
				}
				assertTradeWireValue(t, captured.biz, "order_type", `"`+factory.name+`"`)
				assertTradeWireValue(t, captured.biz, "trading_session_type", `"RTH"`)
				assertTradeWireValue(t, captured.biz, "time_in_force", `"DAY"`)
				if _, ok := captured.biz["outside_rth"]; ok {
					t.Errorf("outside_rth should be omitted when false")
				}
				for _, key := range []string{"limit_price", "aux_price", "conditions", "trigger_count"} {
					if _, ok := captured.biz[key]; ok {
						t.Errorf("unexpected field %s", key)
					}
				}
			})
		}
	}
}

func TestAuctionOutsideRthNotAddedToManualOrdersOrModify(t *testing.T) {
	server, requests := captureTradeServer(t, map[string]interface{}{"id": 42, "isPass": true})
	tc := newTestTradeClient(server.URL)
	manual := model.OrderRequest{OrderType: "MOO"}
	factory := model.MOCOrder("", "AAPL", "STK", "BUY", 1)

	if _, err := tc.PlaceOrder(manual); err != nil {
		t.Fatal(err)
	}
	placed := <-requests
	if _, err := tc.PreviewOrder(manual); err != nil {
		t.Fatal(err)
	}
	previewed := <-requests
	if _, err := tc.ModifyOrder(42, factory); err != nil {
		t.Fatal(err)
	}
	modified := <-requests
	for _, request := range []capturedTradeRequest{placed, previewed, modified} {
		if _, ok := request.biz["outside_rth"]; ok {
			t.Errorf("%s added outside_rth to a request without a factory default", request.method)
		}
	}
}

func TestAuctionOrderWireExplicitOverrides(t *testing.T) {
	for _, factory := range []struct {
		name  string
		build func(string, string, string, string, int64) model.OrderRequest
	}{
		{"MOO", model.MOOOrder}, {"MOC", model.MOCOrder},
	} {
		for _, method := range []string{"place_order", "preview_order"} {
			t.Run(factory.name+"/"+method, func(t *testing.T) {
				server, requests := captureTradeServer(t, map[string]interface{}{"id": 42, "isPass": true})
				tc := newTestTradeClient(server.URL)
				tc.SetSecretKey("client_secret")
				order := factory.build("caller_account", "AAPL", "STK", "BUY", 100)
				order.TimeInForce = "GTC"
				order.TradingSessionType = "FULL"
				// Explicit true is serialized; false is omitted by the native bool tag.
				for _, outsideRth := range []bool{true, false} {
					order.OutsideRth = outsideRth
					var err error
					if method == "place_order" {
						_, err = tc.PlaceOrder(order)
					} else {
						_, err = tc.PreviewOrder(order)
					}
					if err != nil {
						t.Fatal(err)
					}
					captured := <-requests
					if captured.method != method {
						t.Errorf("method = %s, want %s", captured.method, method)
					}
					if outsideRth {
						assertTradeWireValue(t, captured.biz, "outside_rth", "true")
					} else {
						if _, ok := captured.biz["outside_rth"]; ok {
							t.Errorf("outside_rth should be omitted when false")
						}
					}
					assertTradeWireValue(t, captured.biz, "time_in_force", `"GTC"`)
					assertTradeWireValue(t, captured.biz, "trading_session_type", `"FULL"`)
					assertTradeWireValue(t, captured.biz, "order_type", `"`+factory.name+`"`)
					assertTradeWireValue(t, captured.biz, "account", `"test_account"`)
					assertTradeWireValue(t, captured.biz, "secret_key", `"client_secret"`)
					if order.OutsideRth != outsideRth || order.Account != "caller_account" || order.SecretKey != "" {
						t.Fatal("client mutated caller input")
					}
				}
			})
		}
	}
}

func TestOrderWireKeepsExistingDefaults(t *testing.T) {
	for _, method := range []string{"place_order", "preview_order", "modify_order"} {
		t.Run(method, func(t *testing.T) {
			server, requests := captureTradeServer(t, map[string]interface{}{"id": 42, "isPass": true})
			tc := newTestTradeClient(server.URL)
			tc.SetSecretKey("client_secret")
			order := model.MarketOrder("caller_account", "AAPL", "STK", "BUY", 1)
			order.SecretKey = "order_secret"
			order.ID = 42 // 保持现有预览 ID 的传递，不新增操作推断。
			original := order
			var err error
			switch method {
			case "place_order":
				_, err = tc.PlaceOrder(order)
			case "preview_order":
				_, err = tc.PreviewOrder(order)
			case "modify_order":
				_, err = tc.ModifyOrder(42, order)
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(order, original) {
				t.Fatal("client mutated caller's request")
			}
			captured := <-requests
			assertTradeWireValue(t, captured.biz, "secret_key", `"order_secret"`)
			assertTradeWireValue(t, captured.biz, "id", "42")
			assertTradeWireValue(t, captured.biz, "order_type", `"MKT"`)
			for _, key := range []string{"conditions", "trigger_count", "source", "trading_session_type", "total_quantity_scale", "outside_rth"} {
				if _, ok := captured.biz[key]; ok {
					t.Errorf("old request acquired field %s", key)
				}
			}
			logCapturedOrderWire(t, captured, order)
		})
	}
}

// 日志只记录既有 httptest 捕获的完整业务参数与合成输入，不包含签名或真实凭据。
func logCapturedOrderWire(t *testing.T, captured capturedTradeRequest, input model.OrderRequest) {
	t.Helper()
	biz, err := json.Marshal(captured.biz)
	if err != nil {
		t.Fatal(err)
	}
	inputJSON, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(map[string]interface{}{
		"method": captured.method, "biz_content": json.RawMessage(biz), "input": json.RawMessage(inputJSON),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("captured_order_wire=%s", data)
}

func TestOrdersConditionalFilterWire(t *testing.T) {
	for _, method := range []string{"orders", "active_orders", "inactive_orders", "filled_orders"} {
		for _, flag := range []struct {
			name  string
			value *bool
		}{
			{"nil", nil}, {"false", boolPointer(false)}, {"true", boolPointer(true)},
		} {
			t.Run(method+"/"+flag.name, func(t *testing.T) {
				server, requests := captureTradeServer(t, map[string]interface{}{"items": []interface{}{}})
				tc := newTestTradeClient(server.URL)
				req := model.OrdersRequest{IsConditionalOrder: flag.value, PageToken: "next", States: []string{"Submitted"}}
				var err error
				switch method {
				case "orders":
					_, err = tc.Orders(req)
				case "active_orders":
					_, err = tc.ActiveOrders(req)
				case "inactive_orders":
					_, err = tc.InactiveOrders(req)
				case "filled_orders":
					_, err = tc.FilledOrders(req)
				}
				if err != nil {
					t.Fatal(err)
				}
				captured := <-requests
				if captured.method != method {
					t.Errorf("method = %s, want %s", captured.method, method)
				}
				if flag.value == nil {
					if _, ok := captured.biz["is_conditional_order"]; ok {
						t.Error("nil filter should not be sent")
					}
				} else {
					assertTradeWireValue(t, captured.biz, "is_conditional_order", flag.name)
				}
				assertTradeWireValue(t, captured.biz, "account", `"test_account"`)
				assertTradeWireValue(t, captured.biz, "page_token", `"next"`)
				assertTradeWireValue(t, captured.biz, "states", `["Submitted"]`)
				for _, key := range []string{"conditions", "order_status_type", "isConditionalOrder"} {
					if _, ok := captured.biz[key]; ok {
						t.Errorf("unexpected query field %s", key)
					}
				}
			})
		}
	}
}

func boolPointer(value bool) *bool { return &value }

const conditionalOrderHTTPJSON = `{"id":42,"symbol":"AAPL","orderType":"MOC","status":5,"tradingSessionType":"RTH","conditions":[
	{"id":1,"type":"PRICE","value":"100.0000","operator":"GE","conjunction":"OR","contractId":9223372036854770000,"tradingSessionType":"FULL","contractInfo":{
		"secType":"OPT","symbol":"TSLA","expiry":"20261218","strike":"100.0000","market":"US","right":"CALL","contractMajorDescription":"特斯拉期权","contractExtraDescription":""}},
	{"id":2,"type":"ASK_PRICE","value":"200.0000","operator":"LE","contractId":2147483648,"tradingSessionType":"OVERNIGHT","contractInfo":{
		"secType":"STK","symbol":"MSFT","expiry":"","strike":"","market":"US","right":"","contractMajorDescription":"微软","contractExtraDescription":"第二条件"}},
	{"id":2,"type":"BID_PRICE","value":"300.0000","operator":"NE","contractInfo":null},
	{"type":"PRICE","value":"400"}
]}`

func TestConditionalOrderHTTPResponses(t *testing.T) {
	for _, method := range []string{"place_order", "get_order", "orders", "active_orders", "inactive_orders", "filled_orders"} {
		t.Run(method, func(t *testing.T) {
			data := interface{}(json.RawMessage(conditionalOrderHTTPJSON))
			if method == "place_order" {
				data = map[string]interface{}{"id": 42, "orders": []json.RawMessage{json.RawMessage(conditionalOrderHTTPJSON)}}
			} else if method != "get_order" {
				data = map[string]interface{}{"items": []json.RawMessage{json.RawMessage(conditionalOrderHTTPJSON), json.RawMessage(`{"id":43,"orderType":"MOO","conditions":null}`)}}
			}
			server, requests := captureTradeServer(t, data)
			tc := newTestTradeClient(server.URL)
			var orders []model.Order
			var err error
			switch method {
			case "place_order":
				var result *model.PlaceOrderResult
				result, err = tc.PlaceOrder(model.MOCOrder("", "AAPL", "STK", "BUY", 100))
				if err == nil {
					orders = result.Orders
				}
			case "get_order":
				var result *model.Order
				result, err = tc.GetOrder(model.GetOrderRequest{Id: 42})
				if err == nil && result != nil {
					orders = []model.Order{*result}
				}
			case "orders":
				orders, err = tc.Orders(model.OrdersRequest{})
			case "active_orders":
				orders, err = tc.ActiveOrders(model.OrdersRequest{})
			case "inactive_orders":
				orders, err = tc.InactiveOrders(model.OrdersRequest{})
			case "filled_orders":
				orders, err = tc.FilledOrders(model.OrdersRequest{})
			}
			if err != nil {
				t.Fatal(err)
			}
			<-requests
			if len(orders) == 0 || len(orders[0].Conditions) != 4 {
				t.Fatalf("conditions lost in %s: %+v", method, orders)
			}
			order := orders[0]
			if order.Symbol != "AAPL" || order.OrderType != "MOC" || order.Status != "Submitted" || order.TradingSessionType != "RTH" {
				t.Fatalf("existing fields changed: %+v", order)
			}
			for i, want := range []int{1, 2, 2} {
				if order.Conditions[i].ID == nil || *order.Conditions[i].ID != want {
					t.Errorf("group %d lost", i)
				}
			}
			first := order.Conditions[0]
			if first.ContractID == nil || *first.ContractID != 9223372036854770000 || first.Value != "100.0000" || first.TradingSessionType != "FULL" {
				t.Fatalf("condition precision/session lost: %+v", first)
			}
			for i, want := range [][]string{
				{"OPT", "TSLA", "20261218", "100.0000", "US", "CALL", "特斯拉期权", ""},
				{"STK", "MSFT", "", "", "US", "", "微软", "第二条件"},
			} {
				info := order.Conditions[i].ContractInfo
				if info == nil {
					t.Fatalf("condition %d contractInfo lost", i)
				}
				for j, got := range []*string{info.SecType, info.Symbol, info.Expiry, info.Strike, info.Market, info.Right, info.ContractMajorDescription, info.ContractExtraDescription} {
					if got == nil || *got != want[j] {
						t.Errorf("condition %d field %d = %v, want %q", i, j, got, want[j])
					}
				}
			}
			if order.Conditions[2].ContractInfo != nil || order.Conditions[3].ContractInfo != nil || order.Conditions[3].ID != nil {
				t.Fatal("null/missing condition fields fabricated")
			}
			if len(orders) == 2 && (orders[1].OrderType != "MOO" || orders[1].Conditions != nil) {
				t.Fatal("null conditions or native type changed")
			}
		})
	}
}

func TestQueriedConditionsDoNotReturnContractInfoInRequest(t *testing.T) {
	server := mockServer(t, json.RawMessage(conditionalOrderHTTPJSON))
	t.Cleanup(server.Close)
	order, err := newTestTradeClient(server.URL).GetOrder(model.GetOrderRequest{Id: 42})
	if err != nil {
		t.Fatal(err)
	}
	request := model.OrderRequest{}
	for _, condition := range order.Conditions {
		// 显式选择请求七字段，响应模型不能赋给请求列表。
		request.Conditions = append(request.Conditions, model.OrderConditionRequest{
			ID: condition.ID, Type: condition.Type, Value: condition.Value, Operator: condition.Operator,
			Conjunction: condition.Conjunction, ContractID: condition.ContractID, TradingSessionType: condition.TradingSessionType,
		})
	}
	modifyServer, requests := captureTradeServer(t, map[string]interface{}{"id": 42})
	if _, err := newTestTradeClient(modifyServer.URL).ModifyOrder(42, request); err != nil {
		t.Fatal(err)
	}
	captured := <-requests
	var conditions []map[string]json.RawMessage
	if err := json.Unmarshal(captured.biz["conditions"], &conditions); err != nil {
		t.Fatal(err)
	}
	if len(conditions) != 4 {
		t.Fatalf("condition list truncated: %v", conditions)
	}
	for i, condition := range conditions {
		for _, key := range []string{"contractInfo", "contract_info", "symbol", "strike", "secType", "contractId", "tradingSessionType"} {
			if _, ok := condition[key]; ok {
				t.Errorf("condition %d leaked response key %s", i, key)
			}
		}
	}
	assertTradeWireValue(t, conditions[0], "value", `"100.0000"`)
	assertTradeWireValue(t, conditions[0], "contract_id", "9223372036854770000")
}
