# ListEnterpriseSubCustomers

企业主账号在自建平台查询企业子账号信息列表。

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`GET /v2/enterprises/multi-accounts/sub-customers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --fuzzy_query
    optional    integer    query    企业子账号的显示名称、用户名是否按模糊查询。默认值为“0：不按模糊查询”。0：不按模糊查询1：按模糊查询
  --limit
    optional    integer    query    每次查询记录数，默认值为10。
  --offset
    optional    integer    query    偏移量，从0开始，默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
  --org_id
    optional    string    query    子账号归属的组织单元ID。此参数不携带或携带值为空时，不作为筛选条件。
  --sub_customer_account_name
    optional    string    query    企业子账号的账号名。根据fuzzy_query取值决定是否按模糊查询。仅支持前缀匹配、后缀匹配、中间匹配；不支持携带空格查询。此参数不携带或携带值为空时，不作为筛选条件；携带值为空串时，作为筛选条件。
  --sub_customer_display_name
    optional    string    query    企业子账号的显示名称。根据fuzzy_query取值决定是否按模糊查询。仅支持前缀匹配、后缀匹配、中间匹配；不支持携带空格查询。此参数不携带或携带值为空时，不作为筛选条件；携带值为空串时，作为筛选条件。
```

## 请求示例

1. 执行 `hcloud BSSINTL ListEnterpriseSubCustomers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL ListEnterpriseSubCustomers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "fuzzy_query": 1,
    "limit": 1,
    "offset": 1,
    "org_id": "value",
    "sub_customer_account_name": "value",
    "sub_customer_display_name": "value"
  }
}
```

```bash
hcloud BSSINTL ListEnterpriseSubCustomers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    结果集数量，成功才有。
  sub_customer_infos.[N].id
    string    企业子账号的客户ID。
  sub_customer_infos.[N].name
    string    企业子账号的用户名。
  sub_customer_infos.[N].display_name
    string    企业子账号的显示名称。 不限制特殊字符。
  sub_customer_infos.[N].status
    integer    子账号状态： 1：正常2：创建中3：关闭中4：已关闭101：子账号注册中102：子账号待激活
  sub_customer_infos.[N].org_id
    string    子账号归属的组织单元ID。
  sub_customer_infos.[N].org_name
    string    子账号归属的组织单元名称。  说明： 当子账号归属的组织是企业组织根节点时，本属性可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sub_customer_infos": [
    {
      "display_name": "A8****F112",
      "id": "4C2DC9********2F8F890E654589C2F7",
      "name": "A8****F112",
      "org_id": "65419",
      "org_name": "一级组织",
      "status": 1
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
