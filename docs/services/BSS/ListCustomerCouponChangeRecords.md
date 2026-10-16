# ListCustomerCouponChangeRecords

功能描述：客户可以查询自身优惠券的收支明细情况(此接口不适用于伙伴的转售类客户。)

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/promotions/benefits/account-change-records`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --balance_type
    required    string    query    |参数名称：账户类型| |参数的约束及描述：该参数必填，BALANCE_TYPE_COUPON：代金券账户|
  --coupon_id
    optional    string    query    |参数名称：优惠券ID。| |参数的约束及描述：该参数非必填，范围限制：0-64。此参数不携带或携带值为空时，不作为筛选条件。|
  --limit
    optional    integer    query    |参数名称：每次查询的数量| |参数的约束及描述：该参数非必填，范围限制：1-100，默认值为10。此参数不携带或携带值为空时，默认传参为10。|
  --offset
    optional    integer    query    |参数名称：偏移量| |参数的约束及描述：该参数非必填，范围限制：0-2147483647，默认值为0。此参数不携带或携带值为空时，默认传参为0。|
  --revenue_expense_type
    optional    string    query    |参数名称：收支类型| |参数的约束及描述：该参数非必填，REVENUE：收入 EXPENSE：支出。此参数不携带时，不作为筛选条件；此参数携带值不允许为空、空串，有枚举值校验。|
  --trade_id
    optional    string    query    |参数名称：交易ID/订单ID| |参数的约束及描述：该参数非必填，范围限制：0-128。此参数不携带或携带值为空时，不作为筛选条件。|
  --trade_time_begin
    optional    string    query    |参数名称：查询收支明细的开始日期| |参数的约束及描述：该参数非必填，东八区时间，格式为YYYY-MM-DD，此参数不携带、携带值为空时，默认值为一年前的当天日期；此参数不允许携带值为空串，有参数校验。|
  --trade_time_end
    optional    string    query    |参数名称：查询收支明细的结束日期| |参数的约束及描述：该参数非必填，东八区时间，格式为YYYY-MM-DD，此参数不携带、携带值为空时，默认值为当前日期；此参数不允许携带值为空串，有参数校验。|
  --trade_type
    optional    string    query    |参数名称：交易类型| |参数的约束及描述：该参数非必填，ADJUST：激活 DEDEUCT：消费 REFUND：退券 RFROZEN：冻结 EXPIRED：过期清零 COUPONADJUST：划拨 COUPONCANCEL：回收。此参数不携带时，不作为筛选条件；此参数携带值不允许为空、空串，有枚举值校验。|
```

## 请求示例

1. 执行 `hcloud BSS ListCustomerCouponChangeRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListCustomerCouponChangeRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "balance_type": "value",
    "coupon_id": "value",
    "limit": 1,
    "offset": 1,
    "revenue_expense_type": "value",
    "trade_id": "value",
    "trade_time_begin": "value",
    "trade_time_end": "value",
    "trade_type": "value"
  }
}
```

```bash
hcloud BSS ListCustomerCouponChangeRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    |参数名称：返回总条数| |参数的约束及描述：返回总条数|
  currency
    string    |参数名称：币种| |参数约束及描述：CNY：人民币。|
  records.[N].coupon_id
    string    |参数名称：优惠券ID| |参数约束及描述：优惠券ID，范围限制:0-64|
  records.[N].trade_detail_type
    string    |参数名称：交易详细类型| |参数约束及描述：交易详细类型，范围限制:0-128， SOURCE_OPERAIION_DEDEUCT：消费(包年/包月) SOURCE_OPERAIION_USAGE：消费(按需) SOURCE_OPERAIION_SAVINGS_PLANS：消费(节省计划) SOURCE_OPERAIION_WRITEOFF：消费(欠费还款) SOURCE_OPERAIION_EXPIRECLEAR：过期清零 SOURCE_OPERAIION_UNSUBSCRIBE：退券(退订) SOURCE_OPERAIION_UNFROZEN：退券(流程中) SOURCE_OPERAIION_RFROZEN：退券(流程中) SOURCE_OPERAIION_PRIZE：激活 SOURCE_OPERAIION_BILLREFUND：调账(华为核销) SOURCE_OPERATION_COUPONCANCEL：优惠券回收 SOURCE_OPERATION_DEPOSIT_FROZEN：保证金冻结 SOURCE_OPERATION_DEPOSIT_UNFROZEN：保证金解冻 SOURCE_OPERATION_RETRIEVE：回收(企业回收) SOURCE_OPERATION_TRANSFER：划拨(企业划拨)|
  records.[N].trade_time
    string    |参数名称：交易时间| |参数约束及描述：交易时间，UTC时间，格式：yyyy-MM-ddTHH:mm:ssZ|
  records.[N].trade_id
    string    |参数名称：交易ID/订单ID| |参数约束及描述：交易ID/订单ID，范围限制：0-128|
  records.[N].change_amount
    string    |参数名称：变更金额| |参数约束及描述：变更金额|
  records.[N].balance_after_change
    string    |参数名称：变更后余额| |参数约束及描述：变更后余额|
  records.[N].revenue_expense_type
    string    |参数名称：收支类型| |参数约束及描述：收支类型。REVENUE：收入 EXPENSE：支出|
  records.[N].bill_cycle
    string    |参数名称：账期| |参数约束及描述：账期|
  records.[N].account_name
    string    |参数名称：账号名称| |参数约束及描述：账号名称，范围限制：0-128|
  records.[N].cloud_service_type_name
    string    |参数名称：云服务类型名称| |参数约束及描述：产品的云服务名称，范围限制：0-200|
  records.[N].resource_type_name
    string    |参数名称：资源类型名称| |参数约束及描述：产品的资源类型名称，范围限制：0-200|
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currency": "currency",
  "records": [
    {
      "account_name": "accountName01",
      "balance_after_change": 659.73,
      "bill_cycle": "2019-09",
      "change_amount": 659.73,
      "cloud_service_type_name": "云硬盘",
      "coupon_id": "CP19092406014086E3",
      "resource_type_name": "云硬盘",
      "revenue_expense_type": "REVENUE",
      "trade_detail_type": "SOURCE_OPERAIION_DEDEUCT",
      "trade_id": "ss20190916zero01",
      "trade_time": "2019-09-16T16:00:00Z"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
