# ListInvoices

功能描述：查询发票列表

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{domain_id}}/payments/intl-invoices`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
  --end_time
    required    string    query    发票申请结束时间。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  --limit
    required    integer    query    每页大小。
  --offset
    required    integer    query    页码。
  --start_time
    required    string    query    发票申请开始时间。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
```

## 请求示例

1. 执行 `hcloud BSSINTL ListInvoices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL ListInvoices --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud BSSINTL ListInvoices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    记录数，只有成功的时候才返回这个字段
  invoices.[N].requestId
    string    请求ID。
  invoices.[N].cancelReason
    string    驳回原因。
  invoices.[N].titleType
    integer    开票类型。 0：个人1：企业
  invoices.[N].channelType
    integer    渠道类型。 0：华为云
  invoices.[N].invoiceType
    integer    发票种类。 0：增值税专用发票1：增值税普通发票
  invoices.[N].invoiceTitle
    string    发票抬头。
  invoices.[N].invoiceAmount
    number    已开票金额（美元） 。
  invoices.[N].invoiceMethod
    integer    开票方式。 0：账期1：到账2：订单
  invoices.[N].invoiceClass
    integer    发票类别。 0：税票1：商票
  invoices.[N].invoiceState
    integer    开票状态。 0：草稿1：待审核4：等待导出发票文件5：等待发票文件回填6：等待邮寄确认7：等待回执确认8：完成9：已退票11：等待驳回审核13：退票待审核14：待退票状态回填15：退票失败
  invoices.[N].applyOpera
    string    发票申请人员。
  invoices.[N].addressInfo.address
    string    收件人地址。
  invoices.[N].addressInfo.recipients
    string    收件人。
  invoices.[N].addressInfo.zipCode
    string    收件所在地邮政编码。
  invoices.[N].addressInfo.mobilePhone
    string    收件人手机号码。
  invoices.[N].applyTime
    string    申请时间（UTC时间）。
  invoices.[N].invoiceMode
    string    发票类型。 0：纸质票
  invoices.[N].email
    string    电子发票寄送地。
  invoices.[N].requestMode
    string    申请类型。 0：开票申请1：退票申请2：正向开票已退票
  invoices.[N].srcRequestId
    string    退票时的原申请ID。
  invoices.[N].salesId
    string    签约主体ID。
  invoices.[N].invoiceNo
    string    发票号码。
  invoices.[N].tradeType
    integer    交易类型。 3：结算信用卡扣减4：结算未结清开票5：先开票后到款6：BP月结开票7：充值开票8：包年/包月在线支付开票10：普通提现开票
  invoices.[N].billCycle
    string    发票账期。
  invoices.[N].taxList.[N].taxClass
    string    税种。 VATISSWHTGST
  invoices.[N].taxList.[N].taxRate
    string    税率。
  invoices.[N].taxList.[N].subTaxClass
    string    税种子类。 PISCOFINSCGSTSGSTIGSTISSWHTVAT
  invoices.[N].taxList.[N].taxAmount
    number    税金金额。 单位：美元
  invoices.[N].taxList.[N].taxVisibleFlag
    string    |参数名称：是否展示| |参数的约束及描述：是否展示。Y：展示 N：不展示|
  invoices.[N].taxList.[N].taxAccountingFlag
    string    |参数名称：是否入账| |参数的约束及描述：是否入账。Y：入账 N：不入账|
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
