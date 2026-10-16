# ListSystemUsers

查询运营管理员列表。
由于该接口支持根据email精确搜索用户，存在安全风险。
8.5.0版本后，该接口默认会返回北向账号（user_type=4）。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://{endpoint}/rest/vdc/v3.0/system/users"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|120次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/system/users`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --email
    optional    string    query    邮箱字段支持精确搜索。长度：1到64个字符。
  --enabled
    optional    string    query    使用enabled字段精确搜索。枚举值：true和false。
  --has_email
    optional    string    query    邮箱过滤字段，取值为true时，查询有邮箱信息的运营管理员列表，取值为false时，查询没有邮箱信息的运营管理员列表。
  --has_phone
    optional    string    query    电话过滤字段，取值为true时，查询有电话信息的运营管理员列表，取值为false时，查询没有电话信息的运营管理员列表。
  --limit
    optional    string    query    分页查询每页数量。最小值：1 ，最大值：100 ，默认值：10。
  --name
    optional    string    query    按照名称或显示名字段模糊搜索。长度：1到128个字符。
  --sort_dir
    optional    string    query    排序方向。枚举值：desc 和 asc。默认值为asc。
  --sort_key
    optional    string    query    排序字段。枚举值：name,create_at。默认值为name。
  --start
    optional    string    query    分页查询起始索引。最小值：0 ，最大值：2147483647 ，默认值：0。
  --user_type
    optional    string    query    用户认证类型。本地认证类型值为0，SAML认证类型值为1，LDAP认证类型值为2，机机用户值为4，CAS认证类型值为5，OAuth认证类型值为6。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListSystemUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListSystemUsers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "email": "value",
    "enabled": "value",
    "has_email": "value",
    "has_phone": "value",
    "limit": "value",
    "name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "user_type": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListSystemUsers --cli-profile=profileName --cli-jsonInput=request.json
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
      "areacode": null,
      "create_at": "2023-06-25 07:59:18.000000",
      "description": null,
      "display_name": "fsdfsd",
      "domain_id": "6ff2a386c4d44a1693a3475704ce1009",
      "domain_name": "mo_bss_admin",
      "email": null,
      "enabled": "true",
      "id": "ff68328f6e754d818ec9260bc6d7f887",
      "name": "admin_test",
      "phone": null,
      "resource_tenant_id": null,
      "roles": [
        {
          "description": null,
          "display_name": "Operation Admin",
          "id": "6ff2a386c4d44a1693a3475704ce1009",
          "name": "mo_bss_admin",
          "user_role_type": "1"
        }
      ],
      "user_type": "0",
      "vdc_id": null
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
