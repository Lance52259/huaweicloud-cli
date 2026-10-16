# ListLogGroups

该接口用于查询账号下所有日志组。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud LTS ListLogGroups --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  log_groups
    array    日志组信息。
  log_groups.creation_time
    integer    创建时间
  log_groups.log_group_id
    string    日志组ID
  log_groups.log_group_name
    string    日志组名称
  log_groups.log_group_name_alias
    string    日志组别名
  log_groups.tag
    object    日志流所属标签
  log_groups.tag.{*}
    string    -
  log_groups.ttl_in_days
    integer    日志存储时间 天
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "log_groups": [
    {
      "creation_time": 0,
      "log_group_id": "string",
      "log_group_name": "string",
      "log_group_name_alias": "string",
      "tag": {
        "{*}": "string"
      },
      "ttl_in_days": 0
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "LTS.0414",
  "error_msg": "Invalid token"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "LTS.0001",
  "error_msg": "Invalid projectId"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
