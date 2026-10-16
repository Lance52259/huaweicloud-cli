# ListCosts

客户在自建平台查询成本分析数据。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v4/costs/cost-analysed-bills/query`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言，字段预留。默认zh_cn，枚举：zh_cn：中文 en_us：英文
  --amount_type
    required    string    body    展示的金额类型。PAYMENT_AMOUNT：应付NET_AMOUNT：实付
  --cost_type
    required    string    body    成本类型。ORIGINAL_COST：原始成本AMORTIZED_COST：摊销成本
  --groupby.[N].key
    required    string    body    如果type为tag，此处取值为tag的key。如果type为cost_unit，此处取值为cost_unit的key。如果type为dimension，此处取值如下：CLOUD_SERVICE_TYPE 产品类型RESOURCE_TYPE 产品ASSOCIATED_ACCOUNT 关联账号（企业主名下的所有企业子账号）REGION_CODE 区域AZ_CODE 可用区ENTERPRISE_PROJECT_ID 企业项目RES_SPEC_CODE 产品规格CHARGING_MODE 计费模式USAGE_TYPE 使用量类型BILL_TYPE 账单大类（billtype，前台需转换billdetailtype）BE_ID 运营实体（beid）PAYER_ACCOUNT_ID 支付账号RESOURCE_ID 资源
  --groupby.[N].type
    required    string    body    tag：按照成本标签过滤cost_unit：按照成本分组过滤dimension：默认取值
  --time_condition.begin_time
    required    string    body    查询开始时间，必须是日期格式。当time_measure_id值为1或为空时，格式为YYYY-MM-DD当time_measure_id值为2时，格式为YYYY-MM
  --time_condition.end_time
    required    string    body    查询结束时间：必须是日期格式。当time_measure_id值为1或为空时，格式为YYYY-MM-DD当time_measure_id值为2时，格式为YYYY-MM
  --time_condition.time_measure_id
    required    integer    body    时间单位。1：天2：月
  --filters.[N].filter_factor.key
    optional    string    body    维度分组条件。CLOUD_SERVICE_TYPE：产品类型ASSOCIATED_ACCOUNT：关联账号REGION_CODE：区域RES_SPEC_CODE：规格编码USAGE_TYPE：使用量类型ENTERPRISE_PROJECT_ID：企业项目RESOURCE_ID：资源CHARGING_MODE：计费模式BILL_TYPE：账单类型RESOURCE_TYPE：产品AZ_CODE：可用区BE_ID：运营实体（beid）PAYER_ACCOUNT_ID：交易账号RESOURCE_TAG：成本标签COST_UNIT：成本分组
  --filters.[N].filter_factor.value.[N]
    optional    array<string>    body    过滤器值
  --filters.[N].operator
    optional    integer    body    运算符。0：仅包含1：仅排除 此参数不携带或携带值为null时，不作为筛选条件。
  --limit
    optional    integer    body    每次查询的记录数，默认为10
  --offset
    optional    integer    body    偏移量。从0开始，默认为0
```

## 请求示例

1. 执行 `hcloud BSS ListCosts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListCosts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "amount_type": "value",
    "cost_type": "value",
    "filters": [
      {
        "filter_factor": {
          "key": "value",
          "value": [
            {}
          ]
        },
        "operator": 1
      }
    ],
    "groupby": [
      {
        "key": "value",
        "type": "value"
      }
    ],
    "limit": 1,
    "offset": 1,
    "time_condition": {
      "begin_time": "value",
      "end_time": "value",
      "time_measure_id": 1
    }
  }
}
```

```bash
hcloud BSS ListCosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  currency
    string    货币。 CNY：人民币
  total_count
    integer    总条数。
  cost_data.[N].dimensions.[N].key
    string    分组条件。 产品类型：CLOUD_SERVICE_TYPE企业项目：ENTERPRISE_PROJECT_ID使用量类型：USAGE_TYPE产品：RESOURCE_TYPE可用区：AZ_CODE账单类型：BILL_TYPE关联账号：ASSOCIATED_ACCOUNT规格编码：RES_SPEC_CODE运营实体：BE_ID区域：REGION_CODE计费模式：CHARGING_MODE交易账号：PAYER_ACCOUNT_ID资源tag：RESOURCE_TAG资源id：RESOURCE_ID成本分组：COST_UNIT分拆项：SPLIT_ITEM_NAME
  cost_data.[N].dimensions.[N].value
    string    维度值。
  cost_data.[N].costs.[N].time_dimension_value
    string    时间维度值。 如按天维度，该值为yyyy-mm-dd如按月维度，该值为yyyy-mm
  cost_data.[N].costs.[N].time_measure_id
    integer    时间单位。 1：天2：月
  cost_data.[N].costs.[N].amount
    string    应付或实付的成本金额或均摊金额，具体取决于请求参数。
  cost_data.[N].costs.[N].official_amount
    string    官网价金额。
  cost_data.[N].amount_by_costs
    string    此维度值对应整个时间跨度的成本汇总金额。
  cost_data.[N].official_amount_by_costs
    string    此维度值对应整个时间跨度的官网价汇总金额。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cost_data": [
    {
      "amount_by_costs": "13225.00",
      "costs": [
        {
          "amount": "13225.00",
          "official_amount": "13225.00",
          "time_dimension_value": "2021-08",
          "time_measure_id": 2
        }
      ],
      "dimensions": [
        {
          "key": "tag",
          "value": "Group:noTagKey"
        }
      ],
      "official_amount_by_costs": "13225.00"
    }
  ],
  "currency": "CNY",
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
