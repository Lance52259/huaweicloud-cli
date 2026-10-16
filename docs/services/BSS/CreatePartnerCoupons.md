# CreatePartnerCoupons

合作伙伴可以在拥有的代金券额度范围内为客户下发优惠券。

伙伴登录合作伙伴中心为客户发放代金券请参见[这里](https://support.huaweicloud.com/usermanual-bpconsole/espp_050502.html)。

>![](public_sys-resources/icon-note.gif) **说明：** 
>只能给代售子客户发放优惠券。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/promotions/benefits/partner-coupons`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --customer_ids.[N]
    required    array<string>    body    客户账号ID。您可以调用[查询客户列表](https://support.huaweicloud.com/api-bpconsole/mc_00021.html)接口获取customer_id。
  --face_value
    required    number    body    代金券面值。 单位：元。取值大于0且精确到小数点后2位。
  --quota_id
    required    string    body    优惠券额度ID。该值在查询优惠券额度接口的响应参数中获取。
  --cloud_service_types.[N]
    optional    array<string>    body    允许使用的云服务列表，您可以调用查询云服务类型列表接口获取。 多个云服务产品以“,”隔开，最多支持10个。 默认：空（继承额度上的限制）  说明： 如果额度上有限制云服务类型列表，则优惠券上的限制不能超过额度的限制。如果额度上没有限制，则优惠券上可以随意指定云服务类型。
  --expire_time
    optional    string    body    失效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 此参数不携带或携带值为null时，赋值为发放优惠券额度的失效时间。
  --indirect_partner_id
    optional    string    body    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。云经销商给子客户发放优惠券时，需要携带该参数。除此之外，此参数不做处理。
  --memo
    optional    string    body    发券时的备注信息。 此参数不携带或携带值为null时，不赋值；携带值为空串时，赋值空串。
  --product_ids.[N]
    optional    array<string>    body    允许使用的产品列表。 多个产品以“,”隔开，最多支持10个。 默认：空（继承额度上的限制）  说明： 如果额度上有限制产品列表，则优惠券上的限制不能超过额度的限制。如果额度上没有限制，则优惠券上可以随意指定产品ID。 产品ID需要合作伙伴通过线下获得。
  --valid_time
    optional    string    body    生效时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”。 此参数不携带或携带值为null时，赋值为发放优惠券额度的生效时间。
```

## 请求示例

1. 执行 `hcloud BSS CreatePartnerCoupons --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS CreatePartnerCoupons --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_service_types": [
      {}
    ],
    "customer_ids": [
      {}
    ],
    "expire_time": "value",
    "face_value": 1,
    "indirect_partner_id": "value",
    "memo": "value",
    "product_ids": [
      {}
    ],
    "quota_id": "value",
    "valid_time": "value"
  }
}
```

```bash
hcloud BSS CreatePartnerCoupons --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_details.[N].error_code
    string    状态码。
  error_details.[N].error_msg
    string    错误描述信息。
  error_details.[N].id
    string    出现错误的客户ID或批量处理消息的ID。
  coupon_infos.[N].id
    string    批量发放优惠券成功的客户ID。
  coupon_infos.[N].coupon_id
    string    发放成功的券ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "coupon_infos": [
    {
      "coupon_id": "2018011615520150",
      "id": "f8231a7d11484dfaaea8b70755680c7e"
    }
  ],
  "error_details": [
    {
      "error_code": "",
      "error_msg": "",
      "id": "f8231a7d11484dfaaea8b70755680c7e"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
