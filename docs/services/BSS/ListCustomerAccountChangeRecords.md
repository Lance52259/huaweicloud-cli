# ListCustomerAccountChangeRecords

功能描述：客户可以查询自身的收支明细情况(此接口不适用于伙伴的转售类客户。)

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/accounts/customer-accounts/account-change-records`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --balance_type
    required    string    query    |参数名称：账户类型。BALANCE_TYPE_DEBIT：现金账户BALANCE_TYPE_CREDIT：信用账户| |参数的约束及描述：必填|
  --limit
    optional    integer    query    |参数名称：每页的显示条数| |参数的约束及描述：非必填|
  --offset
    optional    integer    query    |参数名称：偏移量| |参数的约束及描述：非必填|
  --payment_channel_id
    optional    string    query    |参数名称：交易渠道。可以一次查询多个，用逗号分隔。1：支付宝2：银行转账4：支付宝/网银5：微信支付6：提现7：激励返点10：交易模式变更11：调账317：银联（统一支付平台）319：Huawei Pay320：华为支付| |参数的约束及描述：非必填|
  --payment_channel_no
    optional    string    query    |参数名称：交易渠道流水号| |参数的约束及描述：非必填|
  --revenue_expense_type
    optional    string    query    |参数名称：收支类型。REVENUE：收入EXPENSE：支出| |参数的约束及描述：非必填|
  --trade_id
    optional    string    query    |参数名称：交易ID/订单ID| |参数的约束及描述：非必填|
  --trade_time_begin
    optional    string    query    |参数名称：查询收支明细的开始日期| |参数的约束及描述：非必填|
  --trade_time_end
    optional    string    query    |参数名称：查询收支明细的结束日期| |参数的约束及描述：非必填|
  --trade_type
    optional    string    query    |参数名称：交易类型| |参数的约束及描述：该参数非必填，RECHARGE：充值 DEDEUCT：消费 REFUND：退款 RFROZEN：冻结 TRANS：转账，余额和保证金互换（老商务模式，当前已无保证金账户） ADJUST：调账（华为核销等） BEUNBIND：解绑/关联模式切换导致的回收 EXPIRED：过期清零 BONUSCONVERT：奖励金转换（老商务模式，当前已无奖励金账户） TRADE_MODE_TRANSFER：交易模式变更 DEPOSIT：保证金 BEADJUST：经销商拨款 BERETRIEVE：经销商回收。此参数不携带、携带值为空时，不作为筛选条件。|
```

## 请求示例

1. 执行 `hcloud BSS ListCustomerAccountChangeRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListCustomerAccountChangeRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "balance_type": "value",
    "limit": 1,
    "offset": 1,
    "payment_channel_id": "value",
    "payment_channel_no": "value",
    "revenue_expense_type": "value",
    "trade_id": "value",
    "trade_time_begin": "value",
    "trade_time_end": "value",
    "trade_type": "value"
  }
}
```

```bash
hcloud BSS ListCustomerAccountChangeRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    |参数名称：总条数| |参数的约束及描述：总条数|
  currency
    string    |参数名称：币种| |参数约束及描述：币种|
  records.[N].account_change_id
    string    |参数名称：收支明细流水号| |参数约束及描述：收支明细流水号|
  records.[N].trade_detail_type
    string    |参数名称：交易详细类型| |参数约束及描述：交易详细类型|
  records.[N].trade_time
    string    |参数名称：交易时间| |参数约束及描述：交易时间|
  records.[N].trade_id
    string    |参数名称：交易ID/订单ID| |参数约束及描述：交易ID/订单ID|
  records.[N].change_amount
    string    |参数名称：变更金额| |参数约束及描述：变更金额|
  records.[N].balance_after_change
    string    |参数名称：变更后余额| |参数约束及描述：变更后余额|
  records.[N].revenue_expense_type
    string    |参数名称：收支类型| |参数约束及描述：收支类型|
  records.[N].bill_cycle
    string    |参数名称：账期| |参数约束及描述：账期|
  records.[N].payment_channel_id
    string    |参数名称：交易渠道| |参数约束及描述：交易渠道|
  records.[N].payment_channel_no
    string    |参数名称：交易渠道流水号| |参数约束及描述：交易渠道流水号|
  records.[N].consume_time
    string    |参数名称：消费时间| |参数约束及描述：消费时间，UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ。包年/包月：与账单交易时间一致（交易类型为调帐时为账单的计费开始时间和结束时间），按需/分期：为账单的计费开始时间和结束时间。|
  records.[N].account_name
    string    |参数名称：账号名称| |参数约束及描述：账号名称，范围限制：0-128|
  records.[N].cloud_service_type_name
    string    |参数名称：云服务类型名称| |参数约束及描述：产品的云服务名称，范围限制：0-200|
  records.[N].resource_type_name
    string    |参数名称：资源类型名称，该字段为预留字段。| |参数约束及描述：产品的资源类型名称，范围限制：0-200|
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
