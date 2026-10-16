# ListCouponQuotasRecords

华为云总经销商（一级经销商）可以查看给云经销商（二级经销商）发放或回收代金券额度的操作记录。

一级经销商可以登录伙伴中心，进入“客户业务** **\> 代金券管理”，选择“代金券额度”页签，单击“操作记录”查看代金券额度的发放和回收记录。

>![](public_sys-resources/icon-note.gif) **说明：** 
>伙伴也可以单击代金券额度所在行的“操作记录”，查看该代金券额度对应的操作记录日志。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/partners/coupon-quotas/records`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --indirect_partner_id
    optional    string    query    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。为空表示查询所有的代金券额度发放回收记录。不为空表示仅查询与该云经销商相关的代金券额度发放回收记录。默认查询所有云经销商的代金券额度发放回收记录。
  --limit
    optional    integer    query    每次查询的数目。默认值为10。
  --offset
    optional    integer    query    偏移量，从0开始，默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --operation_time_begin
    optional    string    query    查询条件：操作起始时间。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。此参数不携带或携带值为空时，不作为筛选条件。不支持携带值为空串。
  --operation_time_end
    optional    string    query    查询条件：操作截止时间。UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。此参数不携带或携带值为空时，不作为筛选条件。不支持携带值为空串。
  --operation_type
    optional    string    query    操作类型。10：发放额度11：回收额度。此参数不携带或携带值为非枚举值时，不作为筛选条件。
  --parent_quota_id
    optional    string    query    父额度ID。这即华为云总经销商给云经销商发放代金券额度时，华为云总经销商的额度ID，或者从云经销商回收代金券额度时，回收的华为云总经销商的额度ID。此参数不携带或携带值为空时，不作为筛选条件。携带值为空串或携带值为null时，作为筛选条件。
  --quota_id
    optional    string    query    云经销商的代金券额度ID。获取方法请参见[查询优惠券额度](https://support.huaweicloud.com/api-bpconsole/mp_02003.html)。即华为云总经销商给云经销商发放代金券额度时，产生的云经销商的代金券额度ID，或者从云经销商回收代金券额度时，云经销商的代金券额度ID。此参数不携带或携带值为空时，不作为筛选条件。
```

## 请求示例

1. 执行 `hcloud BSS ListCouponQuotasRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListCouponQuotasRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "indirect_partner_id": "value",
    "limit": 1,
    "offset": 1,
    "operation_time_begin": "value",
    "operation_time_end": "value",
    "operation_type": "value",
    "parent_quota_id": "value",
    "quota_id": "value"
  }
}
```

```bash
hcloud BSS ListCouponQuotasRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    返回总条数。
  records.[N].id
    string    记录ID。
  records.[N].operator
    string    操作员的账号名称。
  records.[N].operation_type
    string    操作类型。 10：发放额度11：回收额度
  records.[N].quota_id
    string    云经销商的代金券额度ID。 即华为云总经销商给云经销商发放代金券额度时，产生的云经销商的代金券额度ID，或者从云经销商回收代金券额度时，云经销商的代金券额度ID。
  records.[N].parent_quota_id
    string    父额度ID。 这即华为云总经销商给云经销商发放代金券额度时，华为云总经销商的额度ID，或者从云经销商回收代金券额度时，回收的华为云总经销商的额度ID。
  records.[N].amount
    number    发放回收的金额。 取值大于0且精确到小数点后2位，单位：元。
  records.[N].operation_time
    string    操作时间，UTC时间，UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。其中，HH范围是0～23，mm和ss范围是0～59。
  records.[N].result
    string    操作结果。 0：成功-1：失败
  records.[N].indirect_partner_account_name
    string    云经销商的账号名。
  records.[N].indirect_partner_id
    string    云经销商ID。
  records.[N].indirect_partner_name
    string    云经销商的公司名称。
  records.[N].remark
    string    备注。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "amount": 1.11,
      "id": "2d3030bdfde74794900ebd6386feb536",
      "indirect_partner_account_name": "jing_echannel_son",
      "indirect_partner_id": "051a8a834180d3fb0f25c006b1998800",
      "indirect_partner_name": "Partner1945",
      "operation_time": "2020-06-18T03:08:22Z",
      "operation_type": "10",
      "operator": "cbc_admin_betam",
      "parent_quota_id": "2019071108095202",
      "quota_id": "2020061803084311",
      "remark": null,
      "result": "0"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
