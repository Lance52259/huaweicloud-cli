# ListSubcustomerMonthlyBills

合作伙伴可查询客户的消费汇总账单，消费按月汇总。

伙伴在伙伴中心查询客户月度消费账单请参见[这里](https://support.huaweicloud.com/usermanual-bpconsole/zh-cn_topic_0072435154.html)。

>![](public_sys-resources/icon-note.gif) **说明：** 
>消费汇总数据仅包含前一天24点前的数据。每天刷新一次，更新前一天的数据。
>该接口用于合作伙伴查询其代售类客户在华为的消费情况，如果输入某个客户ID，则是查询单个客户的，否则是查询该伙伴下所有使用伙伴拨款消费的客户的消费记录（包括退订记录）。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/bills/partner-bills/subcustomer-bills/monthly-sum`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --charge_mode
    required    string    query    计费模式。1：包年/包月；3：按需；11：节省计划|
  --cycle
    required    string    query    消费时间。格式固定为YYYY-MM。示例：2018-08
  --bill_type
    optional    string    query    账单类型。0：消费1：退订2：华为核销 此参数不携带或携带值为空时，不作为筛选条件。
  --cloud_service_type
    optional    string    query    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用[查询云服务类型列表](https://support.huaweicloud.com/api-bpconsole/zh-cn_topic_0000001256679455.html)接口获取。此参数不携带或携带值为空时，不作为筛选条件。
  --customer_id
    optional    string    query    客户账号ID。您可以调用[查询客户列表](https://support.huaweicloud.com/api-bpconsole/mc_00021.html)接口获取customer_id。
  --indirect_partner_id
    optional    string    query    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。如果需要查询云经销商伙伴的子客户的消费汇总账单，必须携带该字段。除此之外，此参数不做处理。
  --limit
    optional    integer    query    每页个数。默认值为10。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
```

## 请求示例

1. 执行 `hcloud BSS ListSubcustomerMonthlyBills --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListSubcustomerMonthlyBills --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "bill_type": "value",
    "charge_mode": "value",
    "cloud_service_type": "value",
    "customer_id": "value",
    "cycle": "value",
    "indirect_partner_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud BSS ListSubcustomerMonthlyBills --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bill_sums.[N].customer_id
    string    客户账号ID。
  bill_sums.[N].cloud_service_type
    string    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。
  bill_sums.[N].cloud_service_type_name
    string    云服务类型名称。例如ECS的云服务类型名称为“弹性云服务器”。
  bill_sums.[N].bill_type
    string    账单类型。 0：正常1：退订2：华为核销
  bill_sums.[N].charge_mode
    string    计费模式。 1：包年/包月3: 按需
  bill_sums.[N].amount
    number    金额。 对于billType=1或者2的账单，该金额为负值。
  bill_sums.[N].debt_amount
    number    欠费金额，指从客户账户扣费的时候，客户账户金额不足，欠费的金额，华为核销或者退订的时候没有该字段。
  bill_sums.[N].adjustment_amount
    number    核销欠款，华为核销或者退订的时候没有该字段。
  bill_sums.[N].discount_amount
    number    折扣金额，华为核销或者退订的时候没有该字段。
  bill_sums.[N].measure_id
    integer    金额单位。 1：元
  bill_sums.[N].account_details.[N].balance_type
    string    账户类型。 BALANCE_TYPE_DEBIT：现金BALANCE_TYPE_CREDIT：信用BALANCE_TYPE_BONUS：奖励BALANCE_TYPE_COUPON：代金券BALANCE_TYPE_RCASH_COUPON 现金券。BALANCE_TYPE_STORED_VALUE_CARD：储值卡消费
  bill_sums.[N].account_details.[N].amount
    number    金额。 对于billType=1或者2的账单，该金额为负值。
  bill_sums.[N].account_details.[N].bill_type
    string    账单类型。 0：正常1：退订2：华为核销
  bill_sums.[N].resource_type_code
    string    资源类型编码，例如ECS的VM为“hws.resource.type.vm”。
  bill_sums.[N].resource_type_name
    string    资源类型名称。例如ECS的资源类型名称为“云主机”。
  count
    integer    总记录数。
  currency
    string    货币编码。 CNY：人民币。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bill_sums": [
    {
      "account_details": [
        {
          "amount": 3500,
          "balance_type": "BALANCE_TYPE_DEBIT",
          "bill_type": "0"
        },
        {
          "amount": 0,
          "balance_type": "BALANCE_TYPE_BONUS",
          "bill_type": "0"
        },
        {
          "amount": 0,
          "balance_type": "BALANCE_TYPE_CREDIT",
          "bill_type": "0"
        },
        {
          "amount": 0,
          "balance_type": "BALANCE_TYPE_COUPON",
          "bill_type": "0"
        },
        {
          "amount": 0,
          "balance_type": "BALANCE_TYPE_RCASH_COUPON",
          "bill_type": "0"
        },
        {
          "amount": 0,
          "balance_type": "BALANCE_TYPE_STORED_VALUE_CARD",
          "bill_type": "0"
        }
      ],
      "adjustment_amount": 0,
      "amount": 3500,
      "bill_type": "0",
      "charge_mode": "1",
      "cloud_service_type": "hws.service.type.ebs",
      "customer_id": "051b9c187500d5340f0cc00f45000440",
      "debt_amount": 0,
      "discount_amount": 0,
      "measure_id": 1,
      "resource_type_code": "hws.service.type.vm"
    }
  ],
  "count": 1,
  "currency": "CNY"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
