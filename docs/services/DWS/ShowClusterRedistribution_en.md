# ShowClusterRedistribution

This API is used to query redistribution details.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/redistribution`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --db_name
    optional    string    query    Database name
  --limit
    optional    integer    query    Size of each page to be queried
  --offset
    optional    integer    query    Offset for the pagination query
  --table_name
    optional    string    query    Table name
  --type
    optional    string    query    Type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS ShowClusterRedistribution --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ShowClusterRedistribution --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "limit": 1,
    "offset": 1,
    "table_name": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS ShowClusterRedistribution --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  redis_info.id
    string    ID
  redis_info.cluster_id
    string    Cluster ID.
  redis_info.start_time
    string    Start time
  redis_info.end_time
    string    End time
  redis_info.status
    string    Running status
  redis_info.redis_conf.redis_mode
    string    Redistribution mode
  redis_info.redis_conf.schedule_conf.schedule_start
    string    Scheduling start time
  redis_info.redis_conf.schedule_conf.schedule_end
    string    Scheduling end time
  redis_info.redis_conf.schedule_conf.schedule_type
    string    Scheduling type
  redis_info.redis_conf.schedule_conf.schedule_date.[N]
    array<integer>    Scheduling date
  redis_info.redis_conf.schedule_conf.schedule_time.[N]
    array<string>    Scheduling time list
  redis_info.redis_conf.parallel_jobs
    integer    Number of parallel jobs
  redis_info.redis_conf.parallel_job
    integer    Number of parallel jobs
  redis_info.redis_conf.priority_policy
    string    **Parameter Explanation**:
    Priority strategy.
    **Value Range**:
    large: Prioritize redistribution of large tables.
    small: Prioritize redistribution of small tables.
    default: Redistribution in default order.
  redis_info.redis_conf.bucket_split_info.current_dn_num
    integer    **Parameter Description**:
    Current number of DN.
    **Value Range**:
    Not applicable.
  redis_info.redis_conf.bucket_split_info.after_scale_out_dn_num
    integer    **Parameter Description**:
    Number of DN after expansion.
    **Value Range**:
    Not applicable.
  redis_info.redis_conf.bucket_split_info.current_bucket_num
    integer    **Parameter Description**:
    The current number of buckets.
    **Value Range**:
    Not applicable.
  redis_info.redis_conf.bucket_split_info.after_scale_out_bucket_num
    integer    **Parameter Description**:
    Number of buckets after expansion.
    **Value Range**:
    Not applicable.
  redis_info.redis_conf.bucket_split_info.is_bucket_split
    boolean    **Parameter Explanation**:
    Whether the expansion involves bucket splitting.
    **Value Range**:
    Not involved.
  redis_info.redis_conf.bucket_split_info.bucket_tilt_rate
    string    **Parameter Explanation**:
    Bucket DN tilt rate, used to measure the imbalance degree of the bucket on the DN node.
    **Value Range**:
    Not applicable.
  redis_info.redis_conf.bucket_split_info.after_scale_out_bucket_tilt_rate
    string    **Parameter Explanation**:
    The skew rate of the bucket DN after expansion, used to measure the imbalance of the bucket on the DN nodes after expansion.
    **Value Range**:
    Not applicable.
  redis_info.redis_progress.bytes_done
    integer    Number of completed bytes
  redis_info.redis_progress.byte_left
    integer    Number of remaining bytes
  redis_info.redis_progress.tables_done
    integer    Completed tables
  redis_info.redis_progress.tables_left
    integer    Remaining tables
  redis_info.redis_progress.table_progress
    integer    Table redistribution progress
  redis_info.redis_progress.total_progress
    integer    Overall progress
  redis_info.redis_progress.redis_rate
    string    Redistribution ratio
  redis_info.redis_progress.estimated_time
    string    Estimated time
  redis_info.redis_progress.completed
    boolean    Completed or not
  redis_info.redis_progress.initialed
    boolean    Initialized or not
  redis_info.redis_progress.fail_count
    integer    Total number of failures
  redis_info.redis_progress.redistributing
    boolean    cm_ctl result
  redis_info.redis_progress.status
    string    Running status
  redis_info.redis_progress.pause_by_user
    boolean    Whether it is suspended by the user
  redis_info.redis_table_detail.data.[N].table_name
    string    Table name
  redis_info.redis_table_detail.data.[N].id
    integer    Unique ID of a table
  redis_info.redis_table_detail.data.[N].schema_name
    string    Schema name
  redis_info.redis_table_detail.data.[N].logical_cluster_name
    string    Logical cluster name
  redis_info.redis_table_detail.data.[N].size
    integer    Table size
  redis_info.redis_table_detail.data.[N].status
    string    Redistribution type. The options are as follows:
      - i: redistribution in progress
      - y: Redistribution is complete.
      - n: Redistribution is not started.
  redis_info.redis_table_detail.total
    integer    Total records
  schedule_mode
    boolean    Scheduling mode
  pause_enable
    boolean    Whether suspension is allowed
  recover_enable
    boolean    Whether resuming is allowed
  retry_enable
    boolean    Whether retry is allowed
  update_enable
    boolean    Whether update is allowed
  control_enable
    boolean    Whether control is allowed
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "control_enable": false,
  "pause_enable": false,
  "recover_enable": true,
  "redis_info": {
    "cluster_id": "37e6956b-17dd-4aef-980d-8ebd9c29f887",
    "end_time": "",
    "id": "1e1006ae-5243-4989-9452-c0217ad08776",
    "redis_conf": {
      "bucket_split_info": {
        "after_scale_out_bucket_num": 32,
        "after_scale_out_bucket_tilt_rate": "16.67%",
        "after_scale_out_dn_num": 6,
        "bucket_tilt_rate": "9.09%",
        "current_bucket_num": 32,
        "current_dn_num": 3,
        "is_bucket_split": false
      },
      "parallel_jobs": 4,
      "priority_policy": "default",
      "redis_mode": "online",
      "schedule_conf": null
    },
    "redis_progress": {
      "byte_left": 0,
      "bytes_done": 7219200,
      "completed": false,
      "estimated_time": "00:12:06",
      "fail_count": 0,
      "initialed": true,
      "pause_by_user": false,
      "redis_rate": "21 MB/s",
      "redistributing": true,
      "status": "FAIL",
      "table_progress": 29,
      "tables_done": 95,
      "tables_left": 230,
      "total_progress": 31
    },
    "redis_table_detail": {
      "data": [
        {
          "id": 2147492808,
          "logical_cluster_name": "v3_logical",
          "schema_name": "public",
          "size": 77815808,
          "status": "i",
          "table_name": "test_69"
        },
        {
          "id": 2147493123,
          "logical_cluster_name": "v3_logical",
          "schema_name": "public",
          "size": 77815808,
          "status": "i",
          "table_name": "test_171"
        },
        {
          "id": 2147493327,
          "logical_cluster_name": "v3_logical",
          "schema_name": "public",
          "size": 77815808,
          "status": "i",
          "table_name": "test_236"
        }
      ],
      "total": 3
    },
    "start_time": "2025-05-15 14:04:00",
    "status": "PAUSE"
  },
  "retry_enable": false,
  "schedule_mode": false,
  "update_enable": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
