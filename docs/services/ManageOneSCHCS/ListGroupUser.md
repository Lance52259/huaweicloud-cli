# ListGroupUser

查询用户组关联用户列表。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/rest/vdc/v3.2/groups/{group_id}/users?start=0&limit=10"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|240次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.2/groups/{{group_id}}/users`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    用户组id
  --limit
    optional    integer    query    分页查询每页数量。最小值：1，最大值：100 ，默认值：100。
  --name
    optional    string    query    用户名称字段支持模糊搜索。
  --other_domain
    optional    boolean    query    是否查询其它租户的用户列表，枚举值true和false。默认值false，查询与用户组同租户的用户;为true时，查询非用户组所在租户下的用户。
  --sort_dir
    optional    string    query    排序方向。枚举值：desc和asc。默认值：asc。
  --sort_key
    optional    string    query    排序字段。枚举值：name。默认值：name。
  --start
    optional    integer    query    分页查询起始索引。最小值：0，最大值：2147483647 ，默认值：0。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListGroupUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListGroupUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "group_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "other_domain": true,
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ListGroupUser --cli-profile=profileName --cli-jsonInput=request.json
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
      "access_mode": null,
      "auth_type": "0",
      "create_at": 1690635296000,
      "description": "after",
      "display_name": "display_name",
      "domain_id": "9d15876f884842c282aba14e53f7959e",
      "domain_name": "domain_name",
      "enabled": true,
      "group_count": null,
      "id": "236b038f4d8445dc8bad18ec744606db",
      "ldap_id": null,
      "login_at": 0,
      "name": "name",
      "preseted": false,
      "tag": "all",
      "user_type": null,
      "vdc_id": "3712227b-070c-4ca1-b5ba-20ef6011490a",
      "vdc_name": "vdc_name"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
