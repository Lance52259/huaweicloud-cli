# PreviewTable

该API用于用于预览表中前10行的内容。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/databases/{{database_name}}/tables/{{table_name}}/preview`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --database_name
    required    string    path    待预览的表所在的数据库名称。
  --table_name
    required    string    path    待预览的表名称。
  --mode
    optional    string    query    预览表的模式，取值为““SYNC””或者““ASYNC””默认值为：“SYNC”。
```

## 请求示例

```bash
hcloud DLI PreviewTable --cli-profile=profileName --project_id=value --database_name=value --table_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
  rows
    array    预览的表内容。
  schema
    array    表的列名称和类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "message",
  "rows": [
    {}
  ],
  "schema": [
    {}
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
