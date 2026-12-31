package model

import "encoding/json"

// Order 订单响应模型。
// 服务端响应字段为 camelCase，此结构体仅用于 unmarshal 查询类接口的返回。
// 下单/改单请使用 OrderRequest。
type Order struct {
	// 交易账户
	Account string `json:"account,omitempty"`
	// 全局订单 ID
	ID int64 `json:"id,omitempty"`
	// 账户自增订单号
	OrderId int64 `json:"orderId,omitempty"`
	// 买卖方向（BUY/SELL）
	Action string `json:"action,omitempty"`
	// 订单类型（MKT/LMT/STP/STP_LMT/TRAIL 等）
	OrderType string `json:"orderType,omitempty"`
	// 总数量（API 返回字段名为 totalQuantity）
	TotalQuantity int64 `json:"totalQuantity,omitempty"`
	// 限价
	LimitPrice float64 `json:"limitPrice,omitempty"`
	// 辅助价格（止损价）
	AuxPrice float64 `json:"auxPrice,omitempty"`
	// 跟踪止损百分比
	TrailingPercent float64 `json:"trailingPercent,omitempty"`
	// 订单状态
	Status string `json:"status,omitempty"`
	// 已成交数量（API 返回字段名为 filledQuantity）
	FilledQuantity int64 `json:"filledQuantity,omitempty"`
	// 平均成交价
	AvgFillPrice float64 `json:"avgFillPrice,omitempty"`
	// 有效期（DAY/GTC/OPG）
	TimeInForce string `json:"timeInForce,omitempty"`
	// 是否允许盘前盘后
	OutsideRth bool `json:"outsideRth,omitempty"`
	// 附加订单（止盈/止损）
	OrderLegs []OrderLeg `json:"orderLegs,omitempty"`
	// 算法参数
	AlgoParams *AlgoParams `json:"algoParams,omitempty"`
	// 股票代码
	Symbol string `json:"symbol,omitempty"`
	// 合约类型
	SecType string `json:"secType,omitempty"`
	// 市场
	Market string `json:"market,omitempty"`
	// 货币
	Currency string `json:"currency,omitempty"`
	// 到期日（期权/期货）
	Expiry string `json:"expiry,omitempty"`
	// 行权价（期权），API 返回为字符串
	Strike string `json:"strike,omitempty"`
	// 看涨/看跌（PUT/CALL），保持 API 原始名 right
	Right string `json:"right,omitempty"`
	// 合约标识符
	Identifier string `json:"identifier,omitempty"`
	// 合约名称
	Name string `json:"name,omitempty"`
	// 佣金
	Commission float64 `json:"commission,omitempty"`
	// 已实现盈亏
	RealizedPnl float64 `json:"realizedPnl,omitempty"`
	// 开仓时间（毫秒时间戳）
	OpenTime int64 `json:"openTime,omitempty"`
	// 更新时间（毫秒时间戳）
	UpdateTime int64 `json:"updateTime,omitempty"`
	// 最新时间（毫秒时间戳）
	LatestTime int64 `json:"latestTime,omitempty"`
	// 备注
	Remark string `json:"remark,omitempty"`
	// 订单来源
	Source string `json:"source,omitempty"`
	// 用户标记
	UserMark string `json:"userMark,omitempty"`
	// 服务端额外返回字段
	ExternalId          string   `json:"externalId,omitempty"`
	TotalQuantityScale  int      `json:"totalQuantityScale,omitempty"`
	FilledQuantityScale int      `json:"filledQuantityScale,omitempty"`
	FilledCashAmount    float64  `json:"filledCashAmount,omitempty"`
	Gst                 float64  `json:"gst,omitempty"`
	Liquidation         bool     `json:"liquidation,omitempty"`
	AttrDesc            string   `json:"attrDesc,omitempty"`
	AttrList            []string `json:"attrList,omitempty"`
	AlgoStrategy        string   `json:"algoStrategy,omitempty"`
	Discount            float64  `json:"discount,omitempty"`
	ReplaceStatus       string   `json:"replaceStatus,omitempty"`
	CancelStatus        string   `json:"cancelStatus,omitempty"`
	CanModify           bool     `json:"canModify,omitempty"`
	CanCancel           bool     `json:"canCancel,omitempty"`
	IsOpen              bool     `json:"isOpen,omitempty"`
	OrderDiscount       float64  `json:"orderDiscount,omitempty"`
	TradingSessionType  string   `json:"tradingSessionType,omitempty"`
	LatestPrice         float64  `json:"latestPrice,omitempty"`
	// 当前条件，保持返回的分组 ID 和列表顺序。
	Conditions []OrderCondition `json:"conditions,omitempty"`
	// 触发次数，可选，由交易系统返回。
	TriggerCount *int `json:"triggerCount,omitempty"`
	// 冰山单：展示数量
	DisplaySize int64 `json:"displaySize,omitempty"`
	// 冰山单：最小展示数量
	MinDisplaySize int64 `json:"minDisplaySize,omitempty"`
	// 冰山单：价检间隔（秒）
	CheckIntervals int64 `json:"checkIntervals,omitempty"`
	// 冰山单：价格类型（LIMIT_PRICE / ASK_PRICE / BID_PRICE / LATEST_PRICE）
	PriceType string `json:"priceType,omitempty"`
	// 冰山单：生效开始时间（epoch ms）
	StartTime int64 `json:"startTime,omitempty"`
	// 冰山单：生效结束时间（epoch ms）
	EndTime int64 `json:"endTime,omitempty"`
}

// OrderCondition 当前条件响应；请求请使用 OrderConditionRequest。
type OrderCondition struct {
	ID                 *int                   `json:"id,omitempty"`
	Type               string                 `json:"type,omitempty"`
	Value              string                 `json:"value,omitempty"`
	Operator           string                 `json:"operator,omitempty"`
	Conjunction        string                 `json:"conjunction,omitempty"`
	ContractID         *int64                 `json:"contractId,omitempty"`
	TradingSessionType string                 `json:"tradingSessionType,omitempty"`
	ContractInfo       *ConditionContractInfo `json:"contractInfo,omitempty"`
}

// ConditionContractInfo 触发合约信息，仅来自响应；不回填主委托合约。
// 可空字符串保留空串、expiry/strike 的原始格式及精度。
type ConditionContractInfo struct {
	SecType                  *string `json:"secType,omitempty"`
	Symbol                   *string `json:"symbol,omitempty"`
	Expiry                   *string `json:"expiry,omitempty"`
	Strike                   *string `json:"strike,omitempty"`
	Market                   *string `json:"market,omitempty"`
	Right                    *string `json:"right,omitempty"`
	ContractMajorDescription *string `json:"contractMajorDescription,omitempty"`
	ContractExtraDescription *string `json:"contractExtraDescription,omitempty"`
}

// OrderLeg 附加订单（止盈/止损）- 响应模型
type OrderLeg struct {
	// 附加订单类型（PROFIT/LOSS）
	LegType string `json:"legType,omitempty"`
	// 价格
	Price float64 `json:"price,omitempty"`
	// 有效期
	TimeInForce string `json:"timeInForce,omitempty"`
	// 数量
	Quantity int64 `json:"quantity,omitempty"`
}

// AlgoParams 算法订单参数 - 响应模型
type AlgoParams struct {
	// 算法策略（TWAP/VWAP）
	AlgoStrategy string `json:"algoStrategy,omitempty"`
	// 开始时间
	StartTime string `json:"startTime,omitempty"`
	// 结束时间
	EndTime string `json:"endTime,omitempty"`
	// 参与率
	ParticipationRate float64 `json:"participationRate,omitempty"`
}

// OrderRequest 订单请求模型。
// 服务端请求体字段为 snake_case，此结构体仅用于 marshal 下单/改单/预览订单等接口。
// 查询返回请使用 Order。
type OrderRequest struct {
	// 交易账户
	Account string `json:"account,omitempty"`
	// 全局订单 ID（修改订单时必填）
	ID int64 `json:"id,omitempty"`
	// 账户自增订单号
	OrderId int64 `json:"order_id,omitempty"`
	// 买卖方向（BUY/SELL）
	Action string `json:"action,omitempty"`
	// 订单类型（MKT/LMT/STP/STP_LMT/TRAIL 等）
	OrderType string `json:"order_type,omitempty"`
	// 总数量
	TotalQuantity int64 `json:"total_quantity,omitempty"`
	// 限价
	LimitPrice float64 `json:"limit_price,omitempty"`
	// 辅助价格（止损价）
	AuxPrice float64 `json:"aux_price,omitempty"`
	// 跟踪止损百分比
	TrailingPercent float64 `json:"trailing_percent,omitempty"`
	// 有效期（DAY/GTC/OPG）
	TimeInForce string `json:"time_in_force,omitempty"`
	// 是否允许盘前盘后
	OutsideRth bool `json:"outside_rth,omitempty"`
	// 综合/模拟账号交易时段，如 PRE_RTH、RTH_POST；空字符串保留服务端默认行为。
	TradingSessionType string `json:"trading_session_type,omitempty"`
	// 附加订单（止盈/止损）
	OrderLegs []OrderLegRequest `json:"order_legs,omitempty"`
	// 算法策略 (TWAP / VWAP) —— 顶层字段,不在 algo_params 里
	AlgoStrategy string `json:"algo_strategy,omitempty"`
	// 算法参数
	AlgoParams *AlgoParamsRequest `json:"algo_params,omitempty"`
	// 股票代码
	Symbol string `json:"symbol,omitempty"`
	// 合约类型
	SecType string `json:"sec_type,omitempty"`
	// 市场
	Market string `json:"market,omitempty"`
	// 货币
	Currency string `json:"currency,omitempty"`
	// 到期日（期权/期货）
	Expiry string `json:"expiry,omitempty"`
	// 行权价（期权）
	Strike string `json:"strike,omitempty"`
	// 看涨/看跌（PUT/CALL）
	Right string `json:"right,omitempty"`
	// 合约标识符
	Identifier string `json:"identifier,omitempty"`
	// 备注
	Remark string `json:"remark,omitempty"`
	// 用户标记
	UserMark string `json:"user_mark,omitempty"`
	// 机构账户鉴权 Secret Key
	SecretKey string `json:"secret_key,omitempty"`
	// 冰山单：展示数量
	DisplaySize int64 `json:"display_size,omitempty"`
	// 冰山单：最小展示数量（缺省等于 display_size）
	MinDisplaySize int64 `json:"min_display_size,omitempty"`
	// 冰山单：价检间隔（秒，默认 30）
	CheckIntervals int64 `json:"check_intervals,omitempty"`
	// 冰山单：价格类型（LIMIT_PRICE / ASK_PRICE / BID_PRICE / LATEST_PRICE，默认 LIMIT_PRICE）
	PriceType string `json:"price_type,omitempty"`
	// 冰山单：生效开始时间（epoch ms，可选）
	StartTime int64 `json:"start_time,omitempty"`
	// 冰山单：生效结束时间（epoch ms，可选）
	EndTime int64 `json:"end_time,omitempty"`
	// GTD 到期时间（epoch ms）
	ExpireTime int64 `json:"expire_time,omitempty"`
	// 盘后委托价格
	AfterHoursPrice float64 `json:"after_hours_price,omitempty"`
	// 批次号
	BatchNo int64 `json:"batch_no,omitempty"`
	// 资金类型（CASH / MARGIN）
	SegType string `json:"seg_type,omitempty"`
	// 按金额下单：委托金额
	Amount float64 `json:"amount,omitempty"`
	// 是否按金额下单
	// Deprecated: 服务端不再需要此字段，by-amount 订单直接设置 Amount。新代码勿使用。
	IsQuantityByAmount *bool `json:"is_quantity_by_amount,omitempty"`
	// 账户分配列表（机构账户）
	AllocAccounts []string `json:"alloc_accounts,omitempty"`
	// 各账户分配份额（与 AllocAccounts 一一对应）
	AllocShares []float64 `json:"alloc_shares,omitempty"`
	// 下单来源
	Source string `json:"source,omitempty"`
	// 下单渠道
	Channel string `json:"channel,omitempty"`
	// 虚拟订单类型
	VirtualOrderType string `json:"virtual_order_type,omitempty"`
	// 虚拟订单 ID
	VirtualId string `json:"virtual_id,omitempty"`
	// 止盈订单 ID（bracket 关联）
	// 注意：wire key 保留驼峰后缀，与 Java SDK @JSONField(name="profit_taker_orderId") 保持一致，勿改为纯 snake_case
	ProfitTakerOrderId int64 `json:"profit_taker_orderId,omitempty"`
	// 止损订单 ID（bracket 关联）
	// 注意：wire key 保留驼峰后缀，与 Java SDK @JSONField(name="stop_loss_orderId") 保持一致，勿改为纯 snake_case
	StopLossOrderId int64 `json:"stop_loss_orderId,omitempty"`
	// 本地流水号
	LocalNo string `json:"local_no,omitempty"`
	// OCA 订单组（One-Cancels-All）
	OcaOrders []*OrderRequest `json:"oca_orders,omitempty"`
	// 多腿期权各腿（MLEG）
	ContractLegs []ContractLegRequest `json:"contract_legs,omitempty"`
	// 组合单类型（如 MLEG）
	ComboType string `json:"combo_type,omitempty"`
	// 数量精度；nil 不传，显式 0 仍保留。
	TotalQuantityScale *int `json:"total_quantity_scale,omitempty"`
	// 显式触发次数；nil 不传，不自动填默认值。
	// 沿既有接口透传，交易系统决定是否使用。
	TriggerCount *int `json:"trigger_count,omitempty"`
	// 创建或显式修改时提交的条件，省略时不从旧单回填。
	Conditions []OrderConditionRequest `json:"conditions,omitempty"`
}

// OrderConditionRequest 条件请求的七个字段，不包含响应合约信息。
type OrderConditionRequest struct {
	// 分组标识，可重复，与列表索引和条件合约 ID 分开。
	ID                 *int   `json:"id,omitempty"`
	Type               string `json:"type,omitempty"`
	Value              string `json:"value,omitempty"` // 保留原数值字符串精度。
	Operator           string `json:"operator,omitempty"`
	Conjunction        string `json:"conjunction,omitempty"`
	ContractID         *int64 `json:"contract_id,omitempty"`
	TradingSessionType string `json:"trading_session_type,omitempty"`
}

// ContractLegRequest 多腿期权单腿定义（MLEG 子腿，对应 Java ContractLeg）
type ContractLegRequest struct {
	Symbol  string `json:"symbol,omitempty"`
	SecType string `json:"sec_type,omitempty"`
	Expiry  string `json:"expiry,omitempty"`
	Strike  string `json:"strike,omitempty"`
	Right   string `json:"right,omitempty"`
	Action  string `json:"action,omitempty"`
	Ratio   *int   `json:"ratio,omitempty"`
}

// OrderLegRequest 附加订单请求模型（止盈/止损）
type OrderLegRequest struct {
	// 附加订单类型（PROFIT/LOSS）
	LegType string `json:"leg_type,omitempty"`
	// 价格
	Price float64 `json:"price,omitempty"`
	// 有效期
	TimeInForce string `json:"time_in_force,omitempty"`
	// 数量
	Quantity int64 `json:"quantity,omitempty"`
}

// AlgoParamsRequest 算法订单参数请求模型 (TWAP / VWAP).
//
// 字段与 Python SDK 的 AlgoParams 对齐。SDK 内部通过 MarshalJSON 把这个
// 对象序列化成网关期望的 [{tag, value}, ...] 数组形式,调用方直接传自然的
// 结构体即可。
//
// 注意: AlgoStrategy 不属于 algo_params —— 它是 OrderRequest 顶层字段。
// 老代码里如果误设 AlgoParams.AlgoStrategy 会被静默丢弃,请改用
// OrderRequest.AlgoStrategy。
type AlgoParamsRequest struct {
	// 开始时间 (epoch-ms, TWAP / VWAP 专用)
	StartTime int64 `json:"start_time,omitempty"`
	// 结束时间 (epoch-ms, TWAP / VWAP 专用)
	EndTime int64 `json:"end_time,omitempty"`
	// 是否尽可能减少交易次数 (VWAP 专用)
	NoTakeLiq *bool `json:"no_take_liq,omitempty"`
	// 是否允许生效时间结束后继续完成成交 (TWAP / VWAP 专用)
	AllowPastEndTime *bool `json:"allow_past_end_time,omitempty"`
	// 参与率 (VWAP 专用, 0.01–0.5)
	ParticipationRate float64 `json:"participation_rate,omitempty"`
}

// MarshalJSON 把 AlgoParamsRequest 序列化成网关期望的 [{tag, value}, ...]
// 数组形式(与 Python SDK 的 AlgoParams.to_dict 保持一致)。
//
// 服务端不接受 algo_params 是 object,只接受 tag/value 数组。这个方法让
// 用户可以传自然的结构体,TWAP / VWAP 订单开箱即用。
func (a AlgoParamsRequest) MarshalJSON() ([]byte, error) {
	type tagValue struct {
		Tag   string      `json:"tag"`
		Value interface{} `json:"value"`
	}
	out := make([]tagValue, 0, 5)
	if a.StartTime != 0 {
		out = append(out, tagValue{Tag: "start_time", Value: a.StartTime})
	}
	if a.EndTime != 0 {
		out = append(out, tagValue{Tag: "end_time", Value: a.EndTime})
	}
	if a.NoTakeLiq != nil {
		out = append(out, tagValue{Tag: "no_take_liq", Value: *a.NoTakeLiq})
	}
	if a.AllowPastEndTime != nil {
		out = append(out, tagValue{Tag: "allow_past_end_time", Value: *a.AllowPastEndTime})
	}
	if a.ParticipationRate != 0 {
		out = append(out, tagValue{Tag: "participation_rate", Value: a.ParticipationRate})
	}
	return json.Marshal(out)
}
