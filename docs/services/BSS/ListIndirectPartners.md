# ListIndirectPartners

华为云总经销商（一级经销商）可以查询云经销商（二级经销商）列表。

一级经销商在伙伴中心查询二级经销商列表的方式请参见[这里](https://support.huaweicloud.com/usermanual-bpconsole/dp_120210.html)。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/partners/indirect-partners/query`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --account_name
    optional    string    body    云经销商伙伴的账号名。 此参数不携带或携带值为空串或携带值为null时，不作为筛选条件。
  --associated_on_begin
    optional    string    body    云经销商关联华为云总经销商的开始时间。 UTC时间（包括时区），比如2016-03-28T00:00:00Z。 此参数不携带或携带值为null时，不作为筛选条件。
  --associated_on_end
    optional    string    body    云经销商关联华为云总经销商的结束时间。 UTC时间（包括时区），比如2016-03-28T00:00:00Z。 此参数不携带或携带值为null时，不作为筛选条件。
  --indirect_partner_id
    optional    string    body    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。 如果需要查询具体某个云经销商伙伴，必须携带该字段。除此之外，此参数不做处理。
  --limit
    optional    integer    body    每次查询的数量限制。默认值为10。
  --offset
    optional    integer    body    偏移量，从0开始。默认值为0。  说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。 例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS ListIndirectPartners --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListIndirectPartners --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "account_name": "account_name",
    "associated_on_begin": "2017-12-17T10:32:02Z",
    "associated_on_end": "2017-12-17T10:32:02Z",
    "indirect_partner_id": "c9e731c4663646988ef4cdb3122837b6",
    "limit": "10",
    "offset": "0"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS ListIndirectPartners --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    符合条件的记录个数，只有成功的时候出现。
  indirect_partners.[N].indirect_partner_id
    string    云经销商ID。
  indirect_partners.[N].mobile_phone
    string    云经销商的手机号码。
  indirect_partners.[N].email
    string    云经销商的邮箱。
  indirect_partners.[N].account_name
    string    云经销商的账户名。
  indirect_partners.[N].name
    string    云经销商的名称。
  indirect_partners.[N].associated_on
    string    云经销商关联华为云总经销商的时间。 UTC时间（包括时区），例如2016-03-28T00:00:00Z。
  indirect_partners.[N].account_manager_id
    string    客户经理登录账户名。
  indirect_partners.[N].account_manager_name
    string    客户经理的名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "indirect_partners": [
    {
      "account_manager_id": "manager_id",
      "account_manager_name": "manager_name",
      "account_name": "account_name",
      "associated_on": "2017-12-17T10:32:02Z",
      "email": "xxx@huawei.com",
      "indirect_partner_id": "c9e731c4663646988ef4cdb3122837b6",
      "mobile_phone": "186xxxxxxxxx",
      "name": "account_name2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
