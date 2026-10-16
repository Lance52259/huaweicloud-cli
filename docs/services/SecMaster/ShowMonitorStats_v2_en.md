# ShowMonitorStats

This API is used to obtain monitoring statistics.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/tables/{{table_id}}/statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --table_id
    required    string    path    Table ID.
  --workspace_id
    required    string    path    Workspace ID.
  --end_timestamp
    optional    integer    body    Timestamp, in ms.
  --start_timestamp
    optional    integer    body    Timestamp, in ms.
```

## Examples

1. Run `hcloud SecMaster ShowMonitorStats/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ShowMonitorStats/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  es_result.domain_id
    string    Tenant ID.
  es_result.project_id
    string    Project ID.
  es_result.workspace_id
    string    Workspace ID.
  es_result.dataspace_id
    string    Data space ID.
  es_result.pipe_id
    string    Pipeline ID.
  es_result.storage_bytes
    integer    Storage bytes.
  es_result.storage_count
    integer    Number of stored records.
  result.[N].{*}
    object    The key is of the string type, and the value is a hash table of the object type.
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
