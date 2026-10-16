# ListIssuedCouponQuotas

华为云总经销商（一级经销商）可以查看发放给云经销商（二级经销商）的代金券额度列表。

一级经销商登录伙伴中心，进入“客户业务** **\> 代金券管理”，选择“已发放代金券额度”可查看代金券额度列表。

>![](public_sys-resources/icon-note.gif) **说明：** 
>调用该接口之前，需通过客户经理联系华为运营人员，为合作伙伴设置代金券发放额度。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/partners/issued-coupon-quotas`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --indirect_partner_id
    optional    string    query    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。如果需要查询云经销商伙伴的代金券额度，必须携带该字段。除此之外，此参数不做处理。
  --limit
    optional    integer    query    每次查询记录数。默认值为10。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --parent_quota_id
    optional    string    query    父额度ID，即华为云总经销商用于发放给云经销商代金券额度的额度ID。此参数不携带时，不作为筛选条件；携带值为空或携带值为空串时，作为筛选条件。
  --quota_id
    optional    string    query    云经销商的代金券额度ID。获取方法请参见查询优惠券额度。此参数不携带或携带值为空时，不作为筛选条件。
```

## 请求示例

1. 执行 `hcloud BSS ListIssuedCouponQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListIssuedCouponQuotas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "indirect_partner_id": "value",
    "limit": 1,
    "offset": 1,
    "parent_quota_id": "value",
    "quota_id": "value"
  }
}
```

```bash
hcloud BSS ListIssuedCouponQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    查询的记录总数。
  quotas.[N].quota_id
    string    已发放的代金券额度ID。
  quotas.[N].quota_type
    integer    额度类型： 0：代金券额度
  quotas.[N].create_time
    string    创建时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  quotas.[N].last_update_time
    string    最后一次更新时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  quotas.[N].quota_value
    number    代金券额度的值，精确到小数点后2位。
  quotas.[N].quota_status
    integer    代金券额度的状态： 0：正常3：失效（包括过期失效和人工设置失效）4：额度调整中（伙伴可以查看该额度，但不能使用该额度发放代金券）5：冻结6：回收
  quotas.[N].balance
    number    剩余的代金券额度，精确到小数点后2位。
  quotas.[N].measure_id
    integer    代金券额度的单位。 1：元。
  quotas.[N].currency
    string    币种。 CNY：人民币
  quotas.[N].effective_time
    string    生效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  quotas.[N].expire_time
    string    失效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  quotas.[N].limit_infos.[N].limit_key
    string    属性key值。
  quotas.[N].limit_infos.[N].limit_values.[N].value1
    string    属性值1。
  quotas.[N].limit_infos.[N].limit_values.[N].value2
    string    属性值2。
  quotas.[N].indirect_partner_id
    string    云经销商ID。
  quotas.[N].indirect_partner_account_name
    string    云经销商账号名。
  quotas.[N].indirect_partner_name
    string    云经销商名称。
  quotas.[N].parent_quota_id
    string    父额度ID，即华为云总经销商用于发放给云经销商代金券额度的额度ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "balance": 0.01,
      "create_time": "2020-06-19T02:58:54Z",
      "currency": "CNY",
      "effective_time": "2020-01-01T16:00:00Z",
      "expire_time": "2020-12-31T15:59:59Z",
      "indirect_partner_account_name": "d_1945",
      "indirect_partner_id": "05bad7a90700d5bf0ff6c00ae40d0ca0",
      "indirect_partner_name": "Partner1945",
      "last_update_time": "2020-06-19T02:59:25Z",
      "limit_infos": [
        {
          "limit_key": "associationType",
          "limit_values": [
            {
              "value1": "3",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "couponFaceValueMax",
          "limit_values": [
            {
              "value1": "-1.00",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "couponFaceValueMin",
          "limit_values": [
            {
              "value1": "-1.00",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "couponNumMax",
          "limit_values": [
            {
              "value1": "-1",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "couponSummaryValueMax",
          "limit_values": [
            {
              "value1": "-1.00",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "isFirstAssociated",
          "limit_values": [
            {
              "value1": "0",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "minBaseValueRatio",
          "limit_values": [
            {
              "value1": "-1",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "minConsumeDiscount",
          "limit_values": [
            {
              "value1": "-1.00000",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "simultaneousUseWithEmpowerDiscount",
          "limit_values": [
            {
              "value1": "0",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "canSetValidTime",
          "limit_values": [
            {
              "value1": "0",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "simultaneousUseWithDiscountCoupon",
          "limit_values": [
            {
              "value1": "0",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "chargeScene",
          "limit_values": [
            {
              "value1": "1",
              "value2": "1"
            },
            {
              "value1": "5",
              "value2": "-1"
            },
            {
              "value1": "2",
              "value2": "-1"
            }
          ]
        },
        {
          "limit_key": "simultaneousUseWithPromotionDiscount",
          "limit_values": [
            {
              "value1": "0",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "simultaneousUseWithPromotionProduct",
          "limit_values": [
            {
              "value1": "0",
              "value2": null
            }
          ]
        }
      ],
      "measure_id": 1,
      "parent_quota_id": "2020010206413502",
      "quota_id": "2020061902584509",
      "quota_status": 6,
      "quota_type": 0,
      "quota_value": 0.01
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
