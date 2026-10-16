# CreateLogGroup

该接口用于创建一个日志组

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释：**
    企业项目ID。获取方式请参见：[获取企业项目ID]。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    default。
  --log_group_name
    required    string    body    需要创建的日志组名称。
  --ttl_in_days
    required    integer    body    日志存储时间（天），取值范围：1-365。
  --log_group_name_alias
    optional    string    body    日志组别名
  --tags.[N].key
    optional    string    body    标签键
  --tags.[N].value
    optional    string    body    标签值
```

## 请求示例

1. 执行 `hcloud LTS CreateLogGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS CreateLogGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "log_group_name": "value",
    "log_group_name_alias": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "ttl_in_days": 1
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud LTS CreateLogGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  log_group_id
    string    创建的日志组的Id。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "log_group_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.0009",
  "error_msg": "Failed to validate the request body"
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
  "error_code": "LTS.0102",
  "error_msg": "Failed to create log group"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
