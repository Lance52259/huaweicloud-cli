# UpdateSqlLimitingRecordNew

更新SQL限流记录

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/sql-limiting/update-sql-limiting-record`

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
    required    string    body    数据库引擎类型
  --item_ids
    optional    string    body    SQL限流规则ID，可组合，用逗号分隔
  --max_connection
    optional    integer    body    最大并发数
  --max_waiting
    optional    integer    body    最大等待时间
```

## 请求示例

1. 执行 `hcloud DAS UpdateSqlLimitingRecordNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS UpdateSqlLimitingRecordNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "engine_type": "value",
    "item_ids": "value",
    "max_connection": 1,
    "max_waiting": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS UpdateSqlLimitingRecordNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  switch_on
    string    开关状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "switch_on": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
