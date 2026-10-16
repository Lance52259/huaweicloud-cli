# ListInteractionRuleGroups

该接口用于智能直播间互动规则库列表。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/smart-live-interaction-rule-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --create_since
    optional    string    query    过滤创建时间>=输入时间的记录。
  --create_until
    optional    string    query    过滤创建时间<=输入时间的记录。
  --group_name
    optional    string    query    规则库名称
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
```

## 请求示例

1. 执行 `hcloud MetaStudio ListInteractionRuleGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListInteractionRuleGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_since": "value",
    "create_until": "value",
    "group_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud MetaStudio ListInteractionRuleGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：
    互动规则总数。
  interaction_rule_groups.[N].group_id
    string    互动规则库ID
  interaction_rule_groups.[N].group_name
    string    互动规则库名称
  interaction_rule_groups.[N].interaction_rules.[N]
    array<string>    互动规则列表。
    > 查询互动规则库列表接口不再返回该内容。请使用查询互动规则库详情接口查具体某个库的规则列表。
  interaction_rule_groups.[N].create_time
    string    创建时间，格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  interaction_rule_groups.[N].update_time
    string    更新时间，格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "interaction_rule_groups": [
    {
      "create_time": "2022-11-30T06:59:55Z",
      "group_id": "26f06524-4f75-4b3a-a853-b649a21aaf66",
      "group_name": "欢迎用户进入",
      "update_time": "2022-12-05T12:30:37Z"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MSS.00000001",
  "error_msg": "Unauthorized"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
