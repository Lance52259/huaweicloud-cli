# CreateTuning

执行SQL诊断，
用于用户执行SQL诊断。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/connections/{{connection_id}}/tuning/create-tuning`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --connection_id
    required    string    path    连接ID
  --database_name
    required    string    body    数据库名称
  --sql_script
    required    string    body    sql脚本
  --node_id
    optional    string    body    节点Id
  --node_type
    optional    string    body    节点类型
  --schema_name
    optional    string    body    schema名称
```

## 请求示例

1. 执行 `hcloud DAS CreateTuning --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS CreateTuning --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "database_name": "value",
    "node_id": "value",
    "node_type": "value",
    "schema_name": "value",
    "sql_script": "value"
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateTuning --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message_id.[N]
    array<string>    诊断信息id
  status
    boolean    状态
  quota_exceeded
    boolean    诊断配额状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message_id": [
    "string"
  ],
  "quota_exceeded": true,
  "status": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
