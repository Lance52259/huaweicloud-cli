# ListSqlJobTemplates

该API用查看用户保存的所有SQL模板。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/sqls`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keyword
    optional    string    query    用于过滤SQL模板的名字。
```

## 请求示例

```bash
hcloud DLI ListSqlJobTemplates --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    是否成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。执行失败时，用于显示执行失败的原因。
  sql_count
    integer    SQL模板总数。
  sqls
    array    -
  sqls.description
    string    SQL模板描述信息。
  sqls.group
    string    分组名称。
  sqls.owner
    string    SQL模板的创建者。
  sqls.sql
    string    SQL模板文本。
  sqls.sql_id
    string    SQL模板ID。
  sqls.sql_name
    string    SQL模板名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "string",
  "sql_count": 0,
  "sqls": [
    {
      "description": "string",
      "group": "string",
      "owner": "string",
      "sql": "string",
      "sql_id": "string",
      "sql_name": "string"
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
