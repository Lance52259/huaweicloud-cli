# AddSqlLimitingRecordNew

新增SQL限流规则

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/sql-limiting/add-sql-limiting-record`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --engine_type
    required    string    body    引擎类型
  --key_str
    required    string    body    限流规则
  --max_connection
    required    integer    body    最大并发数
  --type
    required    string    body    SQL类型
  --automaticity
    optional    boolean    body    是否自动化
  --duration
    optional    integer    body    过期时间
  --his_sql_limiting_switch
    optional    boolean    body    历史会话限流开关
  --max_waiting
    optional    integer    body    最大等待时间
  --node_ids.[N]
    optional    array<string>    body    节点ID列表
```

## 请求示例

1. 执行 `hcloud DAS AddSqlLimitingRecordNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS AddSqlLimitingRecordNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "automaticity": true,
    "duration": 1,
    "engine_type": "value",
    "his_sql_limiting_switch": true,
    "key_str": "value",
    "max_connection": 1,
    "max_waiting": 1,
    "node_ids": [
      {}
    ],
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS AddSqlLimitingRecordNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    boolean    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
