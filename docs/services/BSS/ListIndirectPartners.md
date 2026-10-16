# ListIndirectPartners

华为云总经销商（一级经销商）可以查询云经销商（二级经销商）列表。

一级经销商在伙伴中心查询二级经销商列表的方式请参见[这里](https://support.huaweicloud.com/usermanual-bpconsole/dp_120210.html)。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/partners/indirect-partners/query`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud BSS ListIndirectPartners --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListIndirectPartners --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "account_name": "value",
    "associated_on_begin": "value",
    "associated_on_end": "value",
    "indirect_partner_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud BSS ListIndirectPartners --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
