# EstimateDesktopPoolResize

包周期桌面池变更规格批量询价。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktop-pool/periodic/inquiry/resize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --
    optional    string    body    -
  --desktop_ids.[N]
    optional    array<string>    body    包周期桌面ID列表。 不可同时存在普通桌面和池桌面ID。
  --desktop_pool_id
    optional    string    body    桌面池ID。当desktop_pool_id与desktop_ids同时存在时，取desktop_ids的值，两者不可同时为空。
  --handle_type
    optional    string    body    处理类型
    - ONLY_FOR_EXPAND：仅对新扩容桌面生效
    - FOR_EXPAND_AND_IDLE：对新扩容桌面与空闲桌面生效
    - FOR_EXPAND_AND_ALL：对新扩容桌面与已有全部桌面生效
  --product_id
    optional    string    body    目标规格产品ID。
  --promotion_plan_id
    optional    string    body    促销计划ID。
```

## 请求示例

1. 执行 `hcloud Workspace EstimateDesktopPoolResize --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace EstimateDesktopPoolResize --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "": "value",
    "desktop_ids": [
      {}
    ],
    "desktop_pool_id": "value",
    "handle_type": "value",
    "product_id": "value",
    "promotion_plan_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace EstimateDesktopPoolResize --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_upgrade
    boolean    是否为升配。
  batch_inquiry_rsp_when_upgrade.currency
    string    币种，比如CNY。
  batch_inquiry_rsp_when_upgrade.extend_params
    string    扩展参数。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result
    object    批价基础结果。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.amount
    number    订单总额，即最终优惠后的订单金额(预留实例只包含预付部分)。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.official_website_amount
    number    官网价(预留实例只包含预付部分)。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.original_amount
    number    订单原总额，即优惠前订单总额(预留实例只包含预付部分)。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.official_website_discount_amount
    number    官网价优惠额(预留实例只包含预付部分)。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.optional_discount_amount
    number    可选折扣优惠额(预留实例只包含预付部分)。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.discount_amount
    number    总优惠额(预留实例只包含预付部分)。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.per_amount
    number    总分期金额(批量询价的商品分期周期类型一致，才会有总分期金额，分期周期类型不一致，该信息没有)。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.per_discount_amount
    number    总分期金额的优惠额(perDiscountAmount = perOriginalAmount - perAmount)。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.per_original_amount
    number    总分期金额原价。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.per_period_type
    integer    分期周期类型 2:月 4:小时。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.measure_id
    integer    度量单位。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].id
    string    对应请求体中的ID。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].product_id
    string    产品ID。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].amount
    number    总额，即最终优惠后的金额(预留实例只包含预付部分)。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].discount_amount
    number    优惠额(预留实例只包含预付部分)。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].original_amount
    number    原总额，即优惠前总额(预留实例只包含预付部分)。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].official_website_amount
    number    官网价（非所有接口有该字段）(预留实例只包含预付部分)。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].official_website_discount_amount
    number    官网价优惠额（非所有接口有该字段）(预留实例只包含预付部分)。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].optional_discount_amount
    number    可选折扣优惠额(预留实例只包含预付部分)，如商务折扣、伙伴折扣、促销折扣和折扣券选用时的优惠额（非所有接口有该字段）。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].per_amount
    number    总分期金额(批量询价的商品分期周期类型一致，才会有总分期金额，分期周期类型不一致，该信息没有)。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].per_discount_amount
    number    总分期金额的优惠额(perDiscountAmount = perOriginalAmount - perAmount)。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].per_original_amount
    number    总分期金额原价。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].per_official_website_amount
    number    分期金额的官网价。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].per_official_website_discount_amount
    number    分期金额的官网价官网价优惠额，即：perOfficialWebsiteDiscountAmount =perOriginalAmount-perOfficialWebsiteAmount。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].per_optional_discount_amount
    number    分期金额的可选折扣优惠额，如商务折扣、伙伴折扣、促销折扣和折扣券选用时的优惠额 perOptionalDiscountAmount= perOfficialWebsiteAmount- perAmount。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].per_period_type
    integer    分期周期类型 2:月 4:小时。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].measure_id
    integer    度量单位。
  batch_inquiry_rsp_when_upgrade.official_website_rating_result.product_rating_results.[N].extend_params
    string    扩展参数。
  batch_inquiry_rsp_when_upgrade.optional_discount_rating_results.[N]
    array<string>    结果。
  batch_inquiry_rsp_when_downgrade.ret_code
    string    返回码，恒为0。
  batch_inquiry_rsp_when_downgrade.error_txt
    string    返回信息。
  batch_inquiry_rsp_when_downgrade.amount
    number    总额，即最终优惠后的金额(降配场景下包含退还的现金、现金券、储值卡的总额)。
  batch_inquiry_rsp_when_downgrade.coupon_results.[N].coupon_id
    string    券ID。
  batch_inquiry_rsp_when_downgrade.coupon_results.[N].coupon_type
    string    券类型 302：现金券 303：储值卡。
  batch_inquiry_rsp_when_downgrade.coupon_results.[N].amount
    number    券退的金额。
  batch_inquiry_rsp_when_downgrade.coupon_results.[N].measure_id
    integer    度量单位。'
  batch_inquiry_rsp_when_downgrade.discount_amount
    number    优惠额。
  batch_inquiry_rsp_when_downgrade.original_amount
    number    原总额，即优惠前总额。
  batch_inquiry_rsp_when_downgrade.measure_id
    integer    度量单位标识。
  batch_inquiry_rsp_when_downgrade.currency
    string    货币单位代码（遵循ISO 4217标准）。
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].id
    string    ID标识,同一次询价中不能重复。
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].product_id
    string    变更后的产品ID。
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].amount
    number    总额，即最终优惠后的金额(降配场景下包含退还的现金、现金券、储值卡的总额)。
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].coupon_results.[N].coupon_id
    string    券ID。
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].coupon_results.[N].coupon_type
    string    券类型 302：现金券 303：储值卡。
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].coupon_results.[N].amount
    number    券退的金额。
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].coupon_results.[N].measure_id
    integer    度量单位。'
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].discount_amount
    number    优惠额。
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].original_amount
    number    原总额，即优惠前总额。
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].measure_id
    integer    度量单位标识。
  batch_inquiry_rsp_when_downgrade.product_rating_result.[N].extend_params
    string    扩展参数。
  batch_inquiry_rsp_when_downgrade.extend_params
    string    扩展参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "batch_inquiry_rsp_when_downgrade": {
    "amount": 0,
    "coupon_results": [
      {
        "amount": 0,
        "coupon_id": "string",
        "coupon_type": "string",
        "measure_id": 0
      }
    ],
    "currency": "string",
    "discount_amount": 0,
    "error_txt": "string",
    "extend_params": "string",
    "measure_id": 0,
    "original_amount": 0,
    "product_rating_result": [
      {
        "amount": 0,
        "coupon_results": [
          {
            "amount": 0,
            "coupon_id": "string",
            "coupon_type": "string",
            "measure_id": 0
          }
        ],
        "discount_amount": 0,
        "extend_params": "string",
        "id": "string",
        "measure_id": 0,
        "original_amount": 0,
        "product_id": "string"
      }
    ],
    "ret_code": "string"
  },
  "batch_inquiry_rsp_when_upgrade": {
    "currency": "string",
    "extend_params": "string",
    "official_website_rating_result": {
      "amount": 0,
      "discount_amount": 0,
      "measure_id": 0,
      "official_website_amount": 0,
      "official_website_discount_amount": 0,
      "optional_discount_amount": 0,
      "original_amount": 0,
      "per_amount": 0,
      "per_discount_amount": 0,
      "per_original_amount": 0,
      "per_period_type": 0,
      "product_rating_results": [
        {
          "amount": 0,
          "discount_amount": 0,
          "extend_params": "string",
          "id": "string",
          "measure_id": 0,
          "official_website_amount": 0,
          "official_website_discount_amount": 0,
          "optional_discount_amount": 0,
          "original_amount": 0,
          "per_amount": 0,
          "per_discount_amount": 0,
          "per_official_website_amount": 0,
          "per_official_website_discount_amount": 0,
          "per_optional_discount_amount": 0,
          "per_original_amount": 0,
          "per_period_type": 0,
          "product_id": "string"
        }
      ]
    },
    "optional_discount_rating_results": [
      {
        "amount": 0,
        "best_offer": 0,
        "discount_amount": 0,
        "discount_id": "string",
        "discount_name": "string",
        "discount_ratio": 0,
        "discount_type": 0,
        "measure_id": 0,
        "official_website_amount": 0,
        "official_website_discount_amount": 0,
        "optional_discount_amount": 0,
        "original_amount": 0,
        "per_amount": 0,
        "per_discount_amount": 0,
        "per_official_website_amount": 0,
        "per_official_website_discount_amount": 0,
        "per_optional_discount_amount": 0,
        "per_original_amount": 0,
        "per_period_type": 0,
        "product_rating_results": [
          {
            "amount": 0,
            "discount_amount": 0,
            "extend_params": "string",
            "id": "string",
            "measure_id": 0,
            "official_website_amount": 0,
            "official_website_discount_amount": 0,
            "optional_discount_amount": 0,
            "original_amount": 0,
            "per_amount": 0,
            "per_discount_amount": 0,
            "per_official_website_amount": 0,
            "per_official_website_discount_amount": 0,
            "per_optional_discount_amount": 0,
            "per_original_amount": 0,
            "per_period_type": 0,
            "product_id": "string"
          }
        ],
        "promotion_info": "string",
        "same_ratio_flag": 0
      }
    ]
  },
  "is_upgrade": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
