# ListSlowLogAnalysis

查询慢日志V3

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/slow-log-analysis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in09，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --end_date
    required    number    query    **参数解释**：
    
    结束时间。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --start_date
    required    number    query    **参数解释**：
    
    开始时间。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    
    分页参数: 每页记录数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    大于0且小于等于128。
    
    **默认取值**：
    
    默认值是10。
  --offset
    optional    integer    query    **参数解释**：
    
    分页参数: 起始值。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    大于等于0。
    
    **默认取值**：
    
    默认值是0。
  --order
    optional    string    query    **参数解释**：
    
    排序。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud DDM ListSlowLogAnalysis --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ListSlowLogAnalysis --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_date": 1,
    "limit": 1,
    "offset": 1,
    "order": "value",
    "start_date": 1
  }
}
```

```bash
hcloud DDM ListSlowLogAnalysis --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：
    
    分页参数: 每页记录数。
    
    **参数范围**：
    
    不涉及。
  slow_log_list.[N].query_sample
    string    **参数解释**：
    
    示例。
    
    **参数范围**：
    
    不涉及。
  slow_log_list.[N].database
    string    **参数解释**：
    
    数据库。
    
    **参数范围**：
    
    不涉及。
  slow_log_list.[N].execute_times
    number    **参数解释**：
    
    执行时间。
    
    **参数范围**：
    
    不涉及。
  slow_log_list.[N].avg_rows_examined
    number    **参数解释**：
    
    平均检查行数。
    
    **参数范围**：
    
    不涉及。
  slow_log_list.[N].max_time
    number    **参数解释**：
    
    最大时间。
    
    **参数范围**：
    
    不涉及。
  slow_log_list.[N].avg_time
    number    **参数解释**：
    
    平均时间。
    
    **参数范围**：
    
    不涉及。
  slow_log_list.[N].max_rows_examined
    number    **参数解释**：
    
    最大检查行数。
    
    **参数范围**：
    
    不涉及。
  slow_log_list.[N].rows_examined_sum
    number    **参数解释**：
    
    总检查行数。
    
    **参数范围**：
    
    不涉及。
  slow_log_list.[N].cost_time_sum
    number    **参数解释**：
    
    总耗时。
    
    **参数范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "slowLogList": [],
  "total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200412",
  "error_msg": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
