# ListSqlSampleTemplates

该API用于查询所有SQL样例模板。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/sqls/sample`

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
hcloud DLI ListSqlSampleTemplates --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    请求执行是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
  sqlCount
    integer    样例模板个数。
  sqls
    array    样例模板信息。
  sqls.description
    string    样例模板描述。
  sqls.group
    string    样例模板分组。
  sqls.lang
    string    语言。
  sqls.name
    string    样例模板名称。
  sqls.sql
    string    样例模板内容。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "string",
  "sqlCount": 0,
  "sqls": [
    {
      "description": "string",
      "group": "string",
      "lang": "string",
      "name": "string",
      "sql": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
