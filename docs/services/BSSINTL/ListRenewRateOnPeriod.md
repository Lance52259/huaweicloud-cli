# ListRenewRateOnPeriod

功能描述：客户在自建平台按照条件查询待续订包年/包月资源续订时候的续订金额

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`POST /v2/bills/ratings/period-resources/renew-rate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --period_num
    required    integer    body    周期数目。如果是月，目前支持1-11 如果是年，目前支持1-3
  --period_type
    required    integer    body    周期类型。2：月 3：年
  --resource_ids.[N]
    required    array<string>    body    资源ID列表。只支持传入主资源ID，最多10个资源ID。
  --include_relative_resources
    optional    boolean    body    是否包含关联资源一起续费询价。true:包含。false:不包含。此参数不携带或携带值为空串时，默认值为“false”。
```

## 请求示例

1. 执行 `hcloud BSSINTL ListRenewRateOnPeriod --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL ListRenewRateOnPeriod --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "include_relative_resources": true,
    "period_num": 1,
    "period_type": 1,
    "resource_ids": [
      {}
    ]
  }
}
```

```bash
hcloud BSSINTL ListRenewRateOnPeriod --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  currency
    string    币种。USD：美元。值为空代表美元。
  renew_inquiry_results.[N].resource_id
    string    资源ID。请求携带“include_relative_resources”字段，会返回关联资源的主资源ID和续订金额
  renew_inquiry_results.[N].amount
    string    主资源（包含从资源）续订金额。单位为美元
  official_website_rating_result.official_website_amount
    string    官网价格。单位为美元
  official_website_rating_result.installment_official_website_amount
    string    分期金额的官网价。 说明：暂只支持ECS产品。
  official_website_rating_result.installment_period_type
    integer    分期付款的周期类型。 2：月。说明：暂只支持ECS产品。
  optional_discount_rating_results.[N].discount_id
    string    折扣优惠ID
  optional_discount_rating_results.[N].amount
    string    总额，即最终优惠后的金额。单位为美元。amount= official_website_amount - discount_amount
  optional_discount_rating_results.[N].official_website_amount
    string    官网价。单位为美元
  optional_discount_rating_results.[N].discount_amount
    string    可选折扣优惠额，如商务折扣、伙伴折扣、促销折扣和折扣券选用时的优惠额。单位为美元
  optional_discount_rating_results.[N].discount_type
    integer    折扣优惠类型。商务授权折扣：605(华为云BE场景下的合同商务折扣)、伙伴授予折扣：606(分销商BE场景下的合同商务折扣)、伙伴设置折扣：607(合作伙伴设置折扣-折扣率)
  optional_discount_rating_results.[N].discount_name
    string    折扣名称
  optional_discount_rating_results.[N].best_offer
    integer    是否为最优折扣。0：不是最优折扣，为缺省值。1：是最优折扣最优折扣：在商务折扣、伙伴折扣中选择（优惠金额最大的折扣为最优，优惠金额相等则按此顺序排优先级），促销折扣，折扣券不参与最优折扣的计算
  optional_discount_rating_results.[N].installment_official_website_amount
    string    分期金额的官网价。 说明：暂只支持ECS产品。
  optional_discount_rating_results.[N].installment_official_discount_amount
    string    分期金额的折扣价。 说明：暂只支持ECS产品。
  optional_discount_rating_results.[N].installment_amount
    string    分期金额的成交价。 说明：分期金额的成交价=分期金额的官网价-分期金额的折扣价。暂只支持ECS产品。
  optional_discount_rating_results.[N].installment_period_type
    integer    分期付款的周期类型。 2：月。 说明：暂只支持ECS产品。
  fail_resource_infos.[N].error_code
    string    状态码。
  fail_resource_infos.[N].error_msg
    string    错误描述信息。
  fail_resource_infos.[N].resource_id
    string    资源ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
