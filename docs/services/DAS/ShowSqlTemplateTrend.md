# ShowSqlTemplateTrend

查询SQL模板趋势

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/fullsql/query-sql-tpl-trend`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_at
    required    integer    query    结束时间，Unix timestamp，单位：毫秒
  --instance_id
    required    string    query    实例ID，实例的唯一标识
  --start_at
    required    integer    query    开始时间，Unix timestamp，单位：毫秒
  --interval_millis
    optional    integer    query    聚合毫秒数
  --node_id
    optional    string    query    节点ID，实例节点的唯一标识
```

## 请求示例

1. 执行 `hcloud DAS ShowSqlTemplateTrend --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowSqlTemplateTrend --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_at": 1,
    "instance_id": "value",
    "interval_millis": 1,
    "node_id": "value",
    "start_at": 1
  }
}
```

```bash
hcloud DAS ShowSqlTemplateTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  interval_millis
    integer    聚合毫秒数
  item_list.[N].execute_at
    integer    执行时间 ms
  item_list.[N].query_time_in500ms
    integer    耗时在500ms的个数
  item_list.[N].query_time_in100ms
    integer    耗时在100ms的个数
  item_list.[N].query_time_in1s
    integer    耗时在1s的个数
  item_list.[N].query_time_over1s
    integer    耗时超过1s的个数
  item_list.[N].query_executions
    integer    总个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
