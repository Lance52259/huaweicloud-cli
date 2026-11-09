# ListSubCustomers

伙伴可以查询合作伙伴的客户信息列表。

伙伴登录合作伙伴中心查询客户信息列表请参见[这里](https://support.huaweicloud.com/usermanual-bpconsole/zh-cn_topic_0072435115.html)。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/partners/sub-customers/query`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --account_name
    optional    string    body    客户登录名称（如果客户创建了IAM用户，此处需要填写主账号登录名称。关于主账号和IAM用户的具体介绍请参见身份管理中“账号”和“IAM用户”的描述）。 支持模糊查询。仅支持前缀匹配、后缀匹配、中间匹配；不支持携带空格查询。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --associated_on_begin
    optional    string    body    关联时间区间段开始，UTC时间。 格式：YYYY-MM-DD'T'hh:mm:ss'Z'，例如“2019-05-06T08:05:01Z”。 此参数不携带或携带值为null时，不作为筛选条件，不支持携带值为空串。
  --associated_on_end
    optional    string    body    关联时间区间段结束，UTC时间。 格式：YYYY-MM-DD'T'hh:mm:ss'Z'，例如“2019-05-06T08:05:01Z”。 此参数不携带或携带值为null时，不作为筛选条件，不支持携带值为空串。
  --association_type
    optional    string    body    关联类型： 1：顾问销售2：代售 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --customer
    optional    string    body    客户的实名认证名称，支持模糊查询。仅支持前缀匹配、后缀匹配、中间匹配；不支持携带空格查询。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --customer_id
    optional    string    body    客户账号ID。您可以调用[查询客户列表](https://support.huaweicloud.com/api-bpconsole/mc_00021.html)接口获取customer_id，或者可以从创建客户接口的响应获取domain_id。此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --indirect_partner_id
    optional    string    body    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。如果需要查询云经销商的子客户列表，必须携带该字段。除此之外，此参数不做处理。
  --label
    optional    string    body    标签，支持模糊查找。仅支持前缀匹配、后缀匹配、中间匹配；不支持携带空格查询；不支持英文大小写模糊匹配查询。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --limit
    optional    integer    body    每次查询的客户数量。默认值为10。
  --offset
    optional    integer    body    偏移量，从0开始。默认值为0。  说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。 例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS ListSubCustomers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListSubCustomers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "account_name": "xxxxx",
    "associated_on_begin": "2019-05-06T08:05:01Z",
    "associated_on_end": "2019-05-06T08:05:01Z",
    "association_type": "2",
    "customer": "王xx",
    "customer_id": "4ar9fjg8ugfxxxxxxxx",
    "indirect_partner_id": "si3fjg8ugfxxxxxxxx",
    "label": "xxxx",
    "limit": "10",
    "offset": "0"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS ListSubCustomers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  customer_infos.[N].customer
    string    实名认证名称。
  customer_infos.[N].account_name
    string    客户登录名称（如果客户创建了子用户，此处返回主账号登录名称）。
  customer_infos.[N].customer_id
    string    客户账号ID。
  customer_infos.[N].associated_on
    string    客户和伙伴关联时间。 UTC时间，格式：yyyy-MM-dd'T'HH:mm:ss'Z'，如“2019-05-06T08:05:01Z”，其中，HH范围是0～23，mm和ss范围是0～59。
  customer_infos.[N].association_type
    string    关联类型： 1：顾问销售2：代售
  customer_infos.[N].label
    string    标签。
  customer_infos.[N].telephone
    string    客户电话号码。
  customer_infos.[N].verified_status
    string    实名认证状态： -1：未实名认证0：实名认证审核中1：实名认证不通过2：已实名认证
  customer_infos.[N].country_code
    string    国家码，电话号码的国家码前缀。 例如：中国 0086。
  customer_infos.[N].customer_type
    integer    客户类型： -1：无类型0：个人1：企业 客户刚注册的时候，没有具体的客户类型，为“-1：无类型”，客户可以在账号中心通过设置客户类型或者在实名认证的时候，选择对应的企业/个人实名认证来决定自己的类型。
  customer_infos.[N].is_frozen
    integer    是否冻结： 0：否1：客户账号冻结2：客户账号和资源冻结 该字段预留。
  customer_infos.[N].account_managers.[N].account_name
    string    客户经理登录名称。
  customer_infos.[N].xaccount_id
    string    伙伴销售平台的用户唯一标识，该标识的具体值由伙伴分配。
  customer_infos.[N].xaccount_type
    string    华为分配给合作伙伴的平台标识。 该标识的具体值由华为分配。获取方法请参见如何获取xaccountType的取值。
  customer_infos.[N].customer_level
    string    客户等级。具体等级体系和权益请参见客户等级体系。 V0V1V2V3V4V5
  customer_infos.[N].email
    string    |参数名称：客户邮箱| |参数的约束及描述：该参数为字符串 范围限制:0-256。|
  count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": "1",
  "customer_infos": [
    {
      "account_managers": [
        {
          "account_name": "tan_ma"
        }
      ],
      "account_name": "betahc_kehu107",
      "associated_on": "2021-01-05T06:35:51Z",
      "association_type": "1",
      "country_code": "0086",
      "customer": "sun***01",
      "customer_id": "0b11fa********870f20c003f6a53940",
      "customer_level": "V0",
      "customer_type": 0,
      "email": "test***@123",
      "is_frozen": "0",
      "label": "sunny",
      "telephone": "134****6666",
      "verified_status": "2",
      "xaccount_id": "98**9707",
      "xaccount_type": "***_IDP"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
