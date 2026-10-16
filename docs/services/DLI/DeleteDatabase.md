# DeleteDatabase

该API用于删除空数据库，若待删除的数据库中存在表，则需先删除其中的所有表。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`DELETE /v1.0/{{project_id}}/databases/{{database_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --database_name
    required    string    path    删除的数据库名称。
  --async
    optional    boolean    query    -
  --cascade
    optional    boolean    query    -
```

## 请求示例

```bash
hcloud DLI DeleteDatabase --cli-profile=profileName --project_id=value --database_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  job_id
    string    异步删除数据库的时候返回的删除作业ID
  job_mode
    string    删除数据库的时候的方式，是同步删除还是异步删除
  job_type
    string    异步执行作业时返回执行删除作业类型
  message
    string    系统提示信息，执行成功时，信息为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "job_id": "string",
  "job_mode": "string",
  "job_type": "string",
  "message": "message"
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
