# ListQuotaCoupons

合作伙伴可以查看所拥有的优惠劵额度。

伙伴登录合作伙伴中心查看所拥有的代金券额度请参见[这里](https://support.huaweicloud.com/usermanual-bpconsole/zh-cn_topic_0072435100.html)。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/partners/coupon-quotas/query`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --create_time_begin
    optional    string    body    创建时间（开始）。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。 输入这个条件，会查询出创建时间大于这个时间的记录。 此参数不携带或携带值为null时，不作为筛选条件。
  --create_time_end
    optional    string    body    创建时间（结束）。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。 输入这个条件，会查询出创建时间小于这个时间的记录。 此参数不携带或携带值为null时，不作为筛选条件。
  --effective_time_begin
    optional    string    body    生效时间（开始）。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。 输入这个条件，会查询出生效时间大于这个时间的记录。 此参数不携带或携带值为null时，不作为筛选条件。
  --effective_time_end
    optional    string    body    生效时间（结束）。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。 输入这个条件，会查询出生效时间小于这个时间的记录。 此参数不携带或携带值为null时，不作为筛选条件。
  --expire_time_begin
    optional    string    body    失效时间（开始）。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。 输入这个条件，会查询出失效时间大于这个时间的记录。 此参数不携带或携带值为null时，不作为筛选条件。
  --expire_time_end
    optional    string    body    失效时间（结束）。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 其中，HH范围是0～23，mm和ss范围是0～59。 输入这个条件，会查询出失效时间小于这个时间的记录。 此参数不携带或携带值为null时，不作为筛选条件。
  --indirect_partner_id
    optional    string    body    云经销商（二级经销商）ID。 华为云总经销商（一级经销商）查询云经销商的优惠券额度时，需要携带该参数；否则只能查询自己的优惠券额度。
  --limit
    optional    integer    body    每次查询记录数。默认值为10。
  --offset
    optional    integer    body    偏移量，从0开始。默认值为0。  说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。 例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --quota_ids.[N]
    optional    array<string>    body    优惠券额度ID列表。 此参数不携带或携带值为空列表或携带值为null时，不作为筛选条件。
  --quota_status_list.[N]
    optional    array<integer>    body    优惠券额度状态列表。 0：正常3：失效（过期失效和人工设置失效）4：额度调整中（伙伴可以查看该额度，但不能使用该额度发放优惠券）5：冻结 此参数不携带或携带值为空列表或携带值为null时，不作为筛选条件。
  --quota_type
    optional    integer    body    优惠券额度的类型。 0：代金券额度1：现金券额度 此参数不携带或携带值为null时，默认值为“0：代金券额度”。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS ListQuotaCoupons --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListQuotaCoupons --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "create_time_begin": "2017-12-17T10:32:02Z",
    "create_time_end": "2017-12-17T10:32:02Z",
    "effective_time_begin": "2019-05-06T08:05:01Z",
    "effective_time_end": "2019-05-06T08:05:01Z",
    "expire_time_begin": "2019-05-06T08:05:01Z",
    "expire_time_end": "2019-05-06T08:05:01Z",
    "indirect_partner_id": "si3fjg8ugfxxxxxxxx",
    "limit": "10",
    "offset": "0",
    "quota_ids": [
      {}
    ],
    "quota_status_list": [
      {}
    ],
    "quota_type": "0"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS ListQuotaCoupons --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    查询总数。
  quotas.[N].quota_id
    string    优惠券额度ID。
  quotas.[N].quota_type
    integer    优惠券额度的类型： 0：代金券额度1：现金券额度
  quotas.[N].create_time
    string    创建时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  quotas.[N].last_update_time
    string    最后一次更新时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。
  quotas.[N].quota_value
    number    优惠券额度的值，精确到小数点后2位。
  quotas.[N].quota_status
    integer    优惠券额度的状态： 0：正常3：失效（过期失效和人工设置失效）4：额度调整中（伙伴可以查看该额度，但不能使用该额度发放优惠券）5：冻结
  quotas.[N].balance
    number    剩余的优惠券额度，精确到小数点后2位。
  quotas.[N].measure_id
    integer    面额单位。 1：元。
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "balance": 2000,
      "create_time": "2020-04-02T06:29:47Z",
      "currency": "CNY",
      "effective_time": "2020-04-01T00:00:00Z",
      "expire_time": "2021-03-31T15:59:59Z",
      "last_update_time": "2020-04-02T06:29:47Z",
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
          "limit_key": "isOnlyForStrictSelected",
          "limit_values": [
            {
              "value1": "1",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "simultaneousUseWithEmpowerDiscount",
          "limit_values": [
            {
              "value1": "1",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "chargeScene",
          "limit_values": [
            {
              "value1": "6",
              "value2": null
            }
          ]
        }
      ],
      "measure_id": 1,
      "quota_id": "2020040206297606",
      "quota_status": 0,
      "quota_type": 1,
      "quota_value": 2000
    },
    {
      "balance": 2000,
      "create_time": "2020-04-02T06:17:03Z",
      "currency": "CNY",
      "effective_time": "2020-04-01T00:00:00Z",
      "expire_time": "2021-03-31T15:59:59Z",
      "last_update_time": "2020-04-02T06:17:03Z",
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
          "limit_key": "isOnlyForStrictSelected",
          "limit_values": [
            {
              "value1": "1",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "simultaneousUseWithEmpowerDiscount",
          "limit_values": [
            {
              "value1": "1",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "chargeScene",
          "limit_values": [
            {
              "value1": "6",
              "value2": null
            }
          ]
        }
      ],
      "measure_id": 1,
      "quota_id": "2020040206177605",
      "quota_status": 0,
      "quota_type": 1,
      "quota_value": 2000
    },
    {
      "balance": 10000.03,
      "create_time": "2020-04-02T06:16:14Z",
      "currency": "CNY",
      "effective_time": "2020-04-01T00:00:00Z",
      "expire_time": "2021-03-31T15:59:59Z",
      "last_update_time": "2020-04-02T06:16:14Z",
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
          "limit_key": "isOnlyForStrictSelected",
          "limit_values": [
            {
              "value1": "1",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "simultaneousUseWithEmpowerDiscount",
          "limit_values": [
            {
              "value1": "1",
              "value2": null
            }
          ]
        },
        {
          "limit_key": "chargeScene",
          "limit_values": [
            {
              "value1": "6",
              "value2": null
            }
          ]
        }
      ],
      "measure_id": 1,
      "quota_id": "2020040206167604",
      "quota_status": 0,
      "quota_type": 1,
      "quota_value": 10000.03
    }
  ],
  "total_count": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
