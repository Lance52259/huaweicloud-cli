# ExecuteTuning

执行调优

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/connections/{{connection_id}}/tuning/exe-tuning`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --database_name
    required    string    body    数据库名称
  --sql_script
    required    string    body    诊断的SQL语句
  --node_id
    optional    string    body    执行节点ID，实例节点的唯一标识
  --node_type
    optional    string    body    执行节点类型，取值范围：master（主节点）、slave（副节点）、readreplica（只读节点）
  --schema_name
    optional    string    body    schema名称，诊断实例类型为postgresql时可用
  --use_default_search_path
    optional    boolean    body    是否使用search_path作为环境变量，诊断实例类型为postgresql时可用
```

## 请求示例

1. 执行 `hcloud DAS ExecuteTuning --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ExecuteTuning --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "database_name": "value",
    "node_id": "value",
    "node_type": "value",
    "schema_name": "value",
    "sql_script": "value",
    "use_default_search_path": true
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ExecuteTuning --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message_id.[N]
    array<string>    SQL诊断消息ID列表
  status
    boolean    诊断任务创建状态
  quota_exceeded
    boolean    是否超过诊断任务创建限额
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
