# ShowAuraStatementQueryMetrics

查询语句监控详情信息。
输入workspace_id，session_id，statement_id，输出此会话下SQL监控数据。
此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/aura-sessions/{{session_id}}/statements/{{statement_id}}/query-metrics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --session_id
    required    string    path    **参数解释**：会话ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --statement_id
    required    string    path    **参数解释**：statement id。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、下划线。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowAuraStatementQueryMetrics --cli-profile=profileName --session_id=value --statement_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].session_id
    string    **参数解释**：会话ID。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
  [N].statement_id
    string    **参数解释**：语句ID。
    **取值范围**：不涉及。
  [N].start_time
    string    **参数解释**：语句开始时间。
    **取值范围**：不涉及。
  [N].duration
    integer    **参数解释**：语句运行时长（单位：ms）。
    **取值范围**：不涉及。
  [N].schema_name
    string    **参数解释**：语句执行时的Schema名称。
    **取值范围**：不涉及。
  [N].query
    string    **参数解释**：查询语句。
    **取值范围**：不涉及。
  [N].query_plan
    string    **参数解释**：语句计划信息。
    **取值范围**：不涉及。
  [N].estimate_total_time
    integer    **参数解释**：预计语句运行时长（单位：ms）。
    **取值范围**：不涉及。
  [N].estimate_left_time
    integer    **参数解释**：预计语句剩余时长（单位：ms）。
    **取值范围**：不涉及。
  [N].startup_coordinator_duration
    integer    **参数解释**：cn启动时长（单位：ms）。
    **取值范围**：不涉及。
  [N].create_session_duration
    integer    **参数解释**：创建会话时长（单位：ms）。
    **取值范围**：不涉及。
  [N].enqueue_statement_duration
    integer    **参数解释**：语句加入任务队列时长（单位：ms）。
    **取值范围**：不涉及。
  [N].queue_duration
    integer    **参数解释**：语句排队时长（单位：ms）。
    **取值范围**：不涉及。
  [N].write_resultset_duration
    integer    **参数解释**：语句写结果集时长（单位：ms）。
    **取值范围**：不涉及。
  [N].parse_time
    integer    **参数解释**：执行前解析时间（单位：ms）。
    **取值范围**：不涉及。
  [N].estimate_memory
    integer    **参数解释**：预计使用内存（单位：MB）。
    **取值范围**：不涉及。
  [N].status
    string    **参数解释**：语句状态，WLM状态。
    **取值范围**：不涉及。
  [N].error_info
    string    **参数解释**：语句报错信息。
    **取值范围**：不涉及。
  [N].dn_time_skew_percent
    integer    **参数解释**：DN时长偏斜百分比（单位：%）。
    **取值范围**：不涉及。
  [N].dn_max_peak_memory
    integer    **参数解释**：DN最大峰值内存（单位：MB）。
    **取值范围**：不涉及。
  [N].dn_average_peak_memory
    integer    **参数解释**：DN平均峰值内存（单位：MB）。
    **取值范围**：不涉及。
  [N].dn_spill_skew_percent
    integer    **参数解释**：dn下盘倾斜率（单位：%）。
    **取值范围**：不涉及。
  [N].dn_write_disk_total_size
    integer    **参数解释**：dn落盘总大小（单位：MB）。
    **取值范围**：不涉及。
  [N].dn_spill_obs_total_size
    integer    **参数解释**：dn溢写OBS总大小（单位：MB）。
    **取值范围**：不涉及。
  [N].cn_spill_obs_size
    integer    **参数解释**：cn溢写OBS大小（单位：MB）。
    **取值范围**：不涉及。
  [N].disk_cache_hit_ratio
    number    **参数解释**：磁盘缓存命中率。
    **取值范围**：不涉及。
  [N].obs_io_req_avg_latency
    integer    **参数解释**：OBS IO请求平均延迟（单位：us）。
    **取值范围**：不涉及。
  [N].obs_io_req_latency_gt_1s
    integer    **参数解释**：OBS IO请求延迟大于1秒的次数。
    **取值范围**：不涉及。
  [N].obs_io_req_latency_gt_10s
    integer    **参数解释**：OBS IO请求延迟大于10秒的次数。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "cn_spill_obs_size": 0,
    "create_session_duration": 12,
    "disk_cache_hit_ratio": 0,
    "dn_average_peak_memory": 0,
    "dn_max_peak_memory": 0,
    "dn_spill_obs_total_size": 0,
    "dn_spill_skew_percent": 0,
    "dn_time_skew_percent": 0,
    "dn_write_disk_total_size": 0,
    "duration": 30168,
    "enqueue_statement_duration": 0,
    "error_info": "",
    "estimate_memory": 4096,
    "obs_io_req_avg_latency": 0,
    "obs_io_req_latency_gt_10s": 0,
    "obs_io_req_latency_gt_1s": 0,
    "parse_time": 76,
    "query": "SELECT write_to_file1212('/work_dir/actor_share/019ebf09-9043-7712-b2f5-457c448921da/1234.txt','***') WITH ARGUMENTS(cpu=0.33, memory=128);",
    "query_plan": "",
    "queue_duration": 0,
    "schema_name": "default_db",
    "session_id": "019ebf09-9043-7712-b2f5-457c448921da",
    "start_time": "2026-06-13T03:32:39.386Z",
    "startup_coordinator_duration": 531,
    "statement_id": "019ebf09-ed4d-7cfe-a577-c752b9a9962c",
    "status": "SUCCESSFUL",
    "write_resultset_duration": 0
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00092031",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please enter parameters in the correct format."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.00090030",
  "error_msg": "Unauthorized requests.",
  "solution_msg": "Check permissions and retry after authorization."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.00090009",
  "error_msg": "The resource not exists.",
  "solution_msg": "Please try to use correct info."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
