# ShowMonitorStats

获取监控统计信息

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/tables/{{table_id}}/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --table_id
    required    string    path    表ID
  --workspace_id
    required    string    path    工作空间ID
  --end_timestamp
    optional    integer    body    毫秒时间戳
  --start_timestamp
    optional    integer    body    毫秒时间戳
```

## 请求示例

1. 执行 `hcloud SecMaster ShowMonitorStats/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ShowMonitorStats/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_timestamp": 1,
    "start_timestamp": 1
  },
  "path": {
    "project_id": "value",
    "table_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster ShowMonitorStats/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  es_result.domain_id
    string    租户ID
  es_result.project_id
    string    项目ID
  es_result.workspace_id
    string    工作空间ID
  es_result.dataspace_id
    string    数据空间ID
  es_result.pipe_id
    string    管道ID
  es_result.storage_bytes
    integer    存储字节数
  es_result.storage_count
    integer    存储条数
  result.[N].{*}
    object    键为字符串类型，值为对象类型的哈希表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "record": {
        "__time": "2026-01-14 15:15:01.367",
        "average_msg_bytes": 0,
        "backlog_bytes": 0,
        "category": "INDEX",
        "domain_id": "0996e744f600f3180f34c014f001b7c0",
        "increment_index_docs_count": 0,
        "increment_index_storage_bytes": 0,
        "increment_subscribe_bytes": 0,
        "index_docs_count": 341904,
        "index_record_time": "2026-01-14T15:15:01+08:00",
        "index_storage_bytes": 1212486835,
        "offloaded_storage_bytes": 0,
        "pipe_id": "2377ba26-6d90-4c90-aa24-0d9874fc9ba1",
        "pipe_name": "sec_hss_vul",
        "produce_bytes": 0,
        "produce_msgs": 0,
        "producer_status_list": [],
        "project_id": "c796dfc5f1644915ae072b7642a2cd93",
        "record_time": 1768374901366,
        "storage_bytes": 1212486835,
        "subscribe_bytes": 0,
        "subscribe_msgs": 0,
        "subscription_status": [],
        "table_id": "fb5fa744-bf09-40a4-be82-8cebd8a2df1d",
        "topic_produce_rate_in_bytes": 0,
        "topic_produce_rate_in_msgs": 0,
        "topic_subscribe_rate_in_bytes": 0,
        "topic_subscribe_rate_in_msgs": 0,
        "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
      }
    },
    {
      "record": {
        "__time": "2026-01-14 15:30:01.966",
        "average_msg_bytes": 0,
        "backlog_bytes": 0,
        "category": "INDEX",
        "domain_id": "0996e744f600f3180f34c014f001b7c0",
        "increment_index_docs_count": 0,
        "increment_index_storage_bytes": 0,
        "increment_subscribe_bytes": 0,
        "index_docs_count": 341904,
        "index_record_time": "2026-01-14T15:30:01+08:00",
        "index_storage_bytes": 1212486835,
        "offloaded_storage_bytes": 0,
        "pipe_id": "2377ba26-6d90-4c90-aa24-0d9874fc9ba1",
        "pipe_name": "sec_hss_vul",
        "produce_bytes": 0,
        "produce_msgs": 0,
        "producer_status_list": [],
        "project_id": "c796dfc5f1644915ae072b7642a2cd93",
        "record_time": 1768375801965,
        "storage_bytes": 1212486835,
        "subscribe_bytes": 0,
        "subscribe_msgs": 0,
        "subscription_status": [],
        "table_id": "fb5fa744-bf09-40a4-be82-8cebd8a2df1d",
        "topic_produce_rate_in_bytes": 0,
        "topic_produce_rate_in_msgs": 0,
        "topic_subscribe_rate_in_bytes": 0,
        "topic_subscribe_rate_in_msgs": 0,
        "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
