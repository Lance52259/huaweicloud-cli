# ListHistorySql

查询用户历史sql

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/lts/history-sql`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --log_group_id
    required    string    query    日志组id
  --log_stream_id
    required    string    query    日志流id
```

## 请求示例

```bash
hcloud LTS ListHistorySql --cli-profile=profileName --project_id=value --log_group_id=value --log_stream_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "last_use_time": 1669689650936,
      "sql_statement": "SELECT *"
    },
    {
      "last_use_time": 1666775421613,
      "sql_statement": "select count(\"t\") as pv"
    },
    {
      "last_use_time": 1666661494805,
      "sql_statement": "SELECT count(\"time\")"
    },
    {
      "last_use_time": 1666598233252,
      "sql_statement": "SELECT count(\"t\")  as pv"
    },
    {
      "last_use_time": 1666598226763,
      "sql_statement": "SELECT count(\"t\") "
    },
    {
      "last_use_time": 1666598222298,
      "sql_statement": "SELECT count(\"t\") as pv"
    },
    {
      "last_use_time": 1666598221585,
      "sql_statement": "SELECT count(\"t\") as p"
    },
    {
      "last_use_time": 1666598220276,
      "sql_statement": "SELECT count(\"t\") as "
    },
    {
      "last_use_time": 1666598212453,
      "sql_statement": "SELECT count(\"t\")"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "message": {
    "code": "LTS.0603",
    "details": "group or stream not exist"
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "message": {
    "code": "LTS.0203",
    "details": "Internal Server Error"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
