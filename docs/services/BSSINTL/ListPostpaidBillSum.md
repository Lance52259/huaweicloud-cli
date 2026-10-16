# ListPostpaidBillSum

功能描述：伙伴可以查询伙伴月度消费账单

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`GET /v2/bills/partner-bills/postpaid-bill-summary`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --bill_cycle
    required    string    query    账单所归属的月份。格式：YYYY-MM。
```

## 请求示例

```bash
hcloud BSSINTL ListPostpaidBillSum --cli-profile=profileName --bill_cycle=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bill_cycle
    string    账单所归属的月份。只有成功才返回这个参数。 格式：YYYY-MM
  initial_amount_due
    number    账单中的应还金额（含税）。 应还金额（包含销项税）=消费金额+退款金额+调账金额
  consume_amount
    number    账单中的消费金额。
  refunds
    number    账单中的退款金额。
  adjustments
    number    账单中的调账金额，即伙伴在账期内的调账信息如：欠款核销金额等。
  tax_amount
    number    账单中的销项税金额，销项税不计入应还金额。
  currency
    string    只有成功才返回这个参数。 美金：USD
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "adjustments": -20,
  "bill_cycle": "2020-12",
  "consume_amount": 140,
  "currency": "USD",
  "initial_amount_due": 90,
  "refunds": -30,
  "tax_amount": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
