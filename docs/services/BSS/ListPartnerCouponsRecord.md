# ListPartnerCouponsRecord

合作伙伴可查看给客户发放和回收优惠券的操作记录。

合作伙伴登录伙伴中心查看、导出代金券操作日志请参见[这里](https://support.huaweicloud.com/usermanual-bpconsole/zh-cn_topic_0072435103.html)。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/promotions/benefits/partner-coupons/records/query`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --coupon_ids
    optional    array<string>    query    代金券ID列表。请从“发放优惠券”接口的响应参数中获取。此参数不携带时，不作为筛选条件；携带值为空列表或携带值为null时，作为筛选条件。
  --customer_id
    optional    string    query    客户账号ID。您可以调用[查询客户列表](https://support.huaweicloud.com/api-bpconsole/mc_00021.html)接口获取customer_id。此参数不携带或携带值为空时，不作为筛选条件；携带值为空串或携带值为null时，作为筛选条件。
  --indirect_partner_id
    optional    string    query    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。华为云总经销商（一级经销商）查询云经销商发放给子客户的优惠券发放记录时，需要携带该参数，否则只能查询发给自己子客户的优惠券发放记录。
  --limit
    optional    integer    query    每页记录数。默认值为10。此参数不携带或携带值为空或携带值为null时，取默认值10；不支持携带值为空串。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。此参数不携带或携带值为空或携带值为null时，取默认值0；不支持携带值为空串。说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --operation_time_begin
    optional    string    query    操作时间（开始）。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。输入这个条件，会查询出操作时间大于这个时间的记录。此参数不携带或携带值为空时，不作为筛选条件；不支持携带值为空串和携带值为null。
  --operation_time_end
    optional    string    query    操作时间（结束）。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。输入这个条件，会查询出操作时间小于这个时间的记录。此参数不携带或携带值为空时，不作为筛选条件；不支持携带值为空串和携带值为null。
  --operation_types
    optional    array<string>    query    操作类型 1：发放，2：手动回收，3：解绑自动回收，4：过期回收，5：退订回收，6：退款充值撤销，7：建立关联回收， 8：切换关联模式自动回收，9：云经销商转移。此参数不携带时，不作为筛选条件；携带值为空列表时，作为筛选条件。
  --quota_id
    optional    string    query    额度ID。请从“查询优惠券额度”接口的响应参数中获取。此参数不携带或携带值为空时，不作为筛选条件；携带值为空串或携带值为null时，作为筛选条件。
  --quota_type
    optional    integer    query    额度类型。0：代金券额度1：现金券额度此参数不携带或携带值为空或携带值为null时，不作为筛选条件；不支持携带值为空串。
  --result
    optional    string    query    操作结果。0：成功-1：失败（非0的记录）此参数不携带或携带值为非枚举值时，不作为筛选条件。
```

## 请求示例

1. 执行 `hcloud BSS ListPartnerCouponsRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListPartnerCouponsRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "coupon_ids": [
      "value1"
    ],
    "customer_id": "value",
    "indirect_partner_id": "value",
    "limit": 1,
    "offset": 1,
    "operation_time_begin": "value",
    "operation_time_end": "value",
    "operation_types": [
      "value1"
    ],
    "quota_id": "value",
    "quota_type": 1,
    "result": "value"
  }
}
```

```bash
hcloud BSS ListPartnerCouponsRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    查询记录总数。
  records.[N].id
    string    该记录的ID。
  records.[N].operation_type
    string    操作类型 1：发放，2：手动回收，3：解绑自动回收，4：过期回收，5：退订回收，6：退款充值撤销，7：建立关联回收， 8：切换关联模式自动回收，9：云经销商转移。
  records.[N].quota_id
    string    额度ID。
  records.[N].quota_type
    integer    额度类型。 0：代金券额度1：现金券额度
  records.[N].coupon_id
    string    代金券ID。
  records.[N].customer_id
    string    客户账号ID。
  records.[N].operation_amount
    number    操作的面额值。单位：元。 发放时，等于面额值；回收时，指每次回收的具体值。
  records.[N].operation_time
    string    操作时间。
  records.[N].result
    string    操作结果。 0：成功-1：失败
  records.[N].remark
    string    操作记录中的备注。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "coupon_id": "CP200619021225J7JJ",
      "customer_id": "068a6d2762fb42288536b6ba57d1ffae",
      "id": "WCw34WJX2cx9jydKBJv",
      "operation_amount": 19.01,
      "operation_time": "2020-06-19T02:12:26Z",
      "operation_type": "1",
      "quota_id": "2020061902124506",
      "quota_type": 0,
      "remark": null,
      "result": "0"
    },
    {
      "coupon_id": "CP2006150657196F0M",
      "customer_id": "068a6d2762fb42288536b6ba57d1ffae",
      "id": "tmxlGvcbSeTKphVksVQ",
      "operation_amount": 0.02,
      "operation_time": "2020-06-15T06:57:35Z",
      "operation_type": "2",
      "quota_id": "20190703022342029",
      "quota_type": 0,
      "remark": null,
      "result": "0"
    },
    {
      "coupon_id": "CP2006150657196F0M",
      "customer_id": "068a6d2762fb42288536b6ba57d1ffae",
      "id": "PXfd0d6VVSXzeKThP7o",
      "operation_amount": 0.02,
      "operation_time": "2020-06-15T06:57:20Z",
      "operation_type": "1",
      "quota_id": "20190703022342029",
      "quota_type": 0,
      "remark": "",
      "result": "0"
    }
  ],
  "total_count": 2141
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
