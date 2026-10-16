# ListUser

查询用户列表，运营管理员可以查询所有用户列表；VDC管理只能查询指定VDC树下的所有用户列表；代维管理员只能查询指定VDC树下的所有用户列表。
由于该接口支持根据email精确搜索用户，存在安全风险。
8.5.0版本后，该接口默认会返回北向账号（user_type=4）。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://{endpoint}/rest/vdc/v3.0/users"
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
- 请求方式：`GET /rest/vdc/v3.0/users`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --email
    optional    string    query    使用邮箱字段精确搜索，长度：1到64个字符。
  --enabled
    optional    string    query    使用enabled字段精确搜索，枚举值：true 和 false。
  --exact
    optional    boolean    query    精确匹配，枚举值：true和false，默认值：false。
  --except_user_names
    optional    string    query    过滤不查询的用户名。
  --level
    optional    string    query    VDC级别列表，默认查询所有可见范围内的VDC级别，与VDC角色配合使用。
  --limit
    optional    string    query    限制每页显示的条目数量，最小值：1，最大值：100 ，默认值：10。
  --name
    optional    string    query    按照名称或显示名字段模糊搜索。长度：1到128个字符。
  --query_string
    optional    string    query    按照角色名称或者用户名称或者租户名称查询。
  --roles
    optional    string    query    角色ID列表，默认查询所有可见范围内的角色。
  --sort_dir
    optional    string    query    排序方向。枚举值：desc 和asc，默认值：asc。
  --sort_key
    optional    string    query    排序字段。枚举值：name,create_at,vdc_name。默认值为name。
  --start
    optional    string    query    分页查询的起始位置，最小值：0 ，最大值：2147483647 ，默认值：0。
  --tenant_id
    optional    string    query    用户归属的租户ID，VDC下用户为VDC ID，资源租户下用户为资源租户ID，运营管理员为运营管理员租户ID。长度：1到36个字符。
  --user_type
    optional    string    query    用户类型。枚举值：'0','1','2','4','5','6'，默认值为'0'。为'0'表示本地认证，为'1'表示SAML认证，为'2'表示LDAP认证，为'4'表示机机用户，为'5'表示CAS认证，为'6'表示OAuth认证。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "email": "value",
    "enabled": "value",
    "exact": true,
    "except_user_names": "value",
    "level": "value",
    "limit": "value",
    "name": "value",
    "query_string": "value",
    "roles": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "tenant_id": "value",
    "user_type": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListUser --cli-profile=profileName --cli-jsonInput=request.json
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
      "create_at": "2019-06-05 13:18:08.0",
      "description": "",
      "display_name": "VDC管理员",
      "domain_id": "0f1e8fb3c52e46cc8cb3c5b38a58ffa8",
      "domain_name": "mo_bss_admin",
      "email": "",
      "enabled": "true",
      "id": "06b38f8a54f7454d92c7768c627019ab",
      "level": null,
      "login_at": "2019-06-05 13:18:08.0",
      "name": "dadad",
      "phone": "",
      "resource_tenant_id": null,
      "roles": [
        {
          "display_name": "Operation Admin",
          "id": "00000000-0000-0000-0000-000000000000",
          "name": "serviceOperationManager",
          "user_role_type": "0"
        }
      ],
      "tags": [
        {
          "key": "key001",
          "value": "value001"
        }
      ],
      "user_type": "0",
      "vdc_id": null,
      "vdc_name": "xxxxx"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
