# ListUsersByVDC

查询指定VDC下用户列表。
由于该接口支持根据email精确搜索用户，存在安全风险。
8.5.0版本后，该接口默认会返回北向账号（user_type=4）。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/vdcs/13f43194-2f54-472f-b03f-aacbd98f9cb4/users"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|180次/分钟|
|吞吐量|30次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/vdcs/{{vdc_id}}/users`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    path    VDC ID，以本VDC ID为根节点，只能包含小写字母、数字、中划线，长度在1-36之间。
  --email
    optional    string    query    邮箱字段支持精确搜索。长度：1到64个字符。
  --enabled
    optional    string    query    使用enabled字段精确搜索。枚举值：true和false。
  --has_email
    optional    string    query    邮箱过滤字段，值为true，false或者为空。
  --has_phone
    optional    string    query    电话过滤字段，值为true，false或者为空。
  --inherit
    optional    string    query    是否全量查询用户。
  --level
    optional    string    query    VDC级别列表，默认查询所有可见范围内的VDC级别，与VDC角色配合使用。
  --limit
    optional    string    query    限制每页显示的条目数量，取值范围1-100。
  --name
    optional    string    query    按照名称或显示名字段模糊搜索。长度：1到128个字符。
  --query_string
    optional    string    query    按照角色名称或用户名称或VDC名称查询。
  --role_tag
    optional    string    query    IAM角色名列表，默认查询所有可见范围内的角色。
  --roles
    optional    string    query    角色ID列表，默认查询所有可见范围内的角色。
  --sort_dir
    optional    string    query    排序方向。枚举值：desc和asc。默认值：asc。
  --sort_key
    optional    string    query    排序字段。枚举值：name,create_at。默认值为name。
  --start
    optional    string    query    分页查询的起始位置，默认从0开始，取值在0-2147483647之间。
  --type
    optional    string    query    已经废弃。
  --user_type
    optional    string    query    按照用户认证类型查询。本地认证类型值为0，SAML认证类型值为1，LDAP认证类型值为2，机机用户值为4，CAS认证类型值为5，OAuth认证类型值为6。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListUsersByVDC --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListUsersByVDC --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "email": "value",
    "enabled": "value",
    "has_email": "value",
    "has_phone": "value",
    "inherit": "value",
    "level": "value",
    "limit": "value",
    "name": "value",
    "query_string": "value",
    "role_tag": "value",
    "roles": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "type": "value",
    "user_type": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListUsersByVDC --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "users": [
    {
      "areacode": "",
      "description": "",
      "domain_id": "213ba5f9668147c8af871cea784022f9",
      "domain_name": "a000001",
      "email": "",
      "enabled": "true",
      "id": "f5cf142a99db4d8bb1628821361496d4",
      "login_at": "2019-08-18 16:27:33.000000",
      "name": "fdsgdsg43453534",
      "phone": "",
      "resource_tenant_id": null,
      "roles": [
        {
          "display_name": "VDC Admin",
          "id": "00000000-0000-0000-0000-000000000001",
          "name": "vdcServiceManager"
        }
      ],
      "vdc_id": "jk34u9tj34t9834ut9434t34",
      "vdc_name": "vdc_123"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
