# ShowAuraStatementQueryMetrics

查询语句监控详情信息。
输入workspace_id，session_id，statement_id，输出此会话下SQL监控数据。
此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/aura-sessions/{{session_id}}/statements/{{statement_id}}/query-metrics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
    required    string    path    **参数解释**：工作空间的ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowAuraStatementQueryMetrics --cli-profile=profileName --session_id=value --statement_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
