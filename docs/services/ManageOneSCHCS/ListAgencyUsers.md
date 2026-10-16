# ListAgencyUsers

查询代维管理员列表。
由于该接口支持根据email精确搜索用户，存在安全风险。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://{endpoint}/rest/vdc/v3.0/agencies/users"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|240次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/agencies/users`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agency_domain_id
    optional    string    query    代维租户ID，长度在1-36之间。
  --email
    optional    string    query    邮箱字段支持精确搜索。长度：0到64个字符。
  --enabled
    optional    string    query    使用enabled字段精确搜索。枚举值：true和false。
  --limit
    optional    string    query    分页查询每页数量。最小值：1 ，最大值：100 ，默认值：10。
  --name
    optional    string    query    名称字段支持模糊搜索。长度：1到128个字符。
  --sort_dir
    optional    string    query    排序方向。枚举值：desc 和 asc。默认值为asc。
  --sort_key
    optional    string    query    排序字段。枚举值：name,create_at。默认值为name。
  --start
    optional    string    query    分页查询起始索引。最小值：0 ，最大值：2147483647 ，默认值：0。
  --user_type
    optional    string    query    用户类型。枚举值：'0','1','2','5','6'。为'0'表示本地认证，为'1'表示SAML认证，为'2'表示LDAP认证，为'5'表示CAS认证，为'6'表示OAuth认证。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListAgencyUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListAgencyUsers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "agency_domain_id": "value",
    "email": "value",
    "enabled": "value",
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
hcloud ManageOneSCHCS ListAgencyUsers --cli-profile=profileName --cli-jsonInput=request.json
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
      "areacode": "000",
      "createAt": "2018-02-26 02:06:08.0",
      "description": "sss",
      "display_name": null,
      "domain_id": "9d0c6e0e71cb4fcd91d939f7f956b3c5",
      "domain_name": "audn_4fadf731-bae8-479c-8f34-71f",
      "email": "",
      "enabled": true,
      "id": "9f99d81af8a243d19c48db7de4e90232",
      "name": "aaa111Test",
      "phone": "",
      "resource_tenant_id": null,
      "roles": [
        {
          "display_name": "Agency Admin",
          "id": "00000000-0000-0000-0000-000000000004",
          "name": "agencyManager"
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
