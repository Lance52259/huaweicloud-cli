# ListQueries

This API is used to query the real-time SQL list.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/dms/queries`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --cluster_id
    required    string    body    Cluster ID
  --conditions.[N].field
    required    string    body    Field name
  --conditions.[N].operator
    required    string    body    Comparison mode:
    For string parameters: =,!=,like,not like
    For int parameters: =,!=,>,<,>=,<=
    For boolean parameters: = ,!=
  --conditions.[N].value
    required    string    body    Field value
  --limit
    required    string    body    Number of records displayed per page
  --offset
    required    string    body    Offset from which the query starts, which is greater or equal to 0.
  --project_id
    required    string    body    Project ID
  --target
    required    string    body    The value is fixed at db_queries.
  --order_by
    optional    string    body    Sorting field
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS ListQueries --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ListQueries --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_id": "string",
    "conditions": [
      {
        "field": "string",
        "operator": "string",
        "value": "string"
      }
    ],
    "limit": "string",
    "offset": "string",
    "order_by": "string",
    "project_id": "string",
    "target": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS ListQueries --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    integer    Response code
  msg
    string    Response message
  data.queries.[N].virtual_cluster_id
    integer    Virtual cluster ID
  data.queries.[N].ctime
    integer    Collection time
  data.queries.[N].pid
    string    Session ID
  data.queries.[N].inst_name
    string    Instance name
  data.queries.[N].waiting
    boolean    Whether the backend is currently waiting on a lock. If yes, the value is true.
  data.queries.[N].enqueue
    string    Resource status in workload management
  data.queries.[N].warning
    string    Warnings related to SQL self-diagnosis and tuning
  data.queries.[N].query
    string    Query statement
  data.queries.[N].lane
    string    Fast or slow lane.
  data.queries.[N].db_name
    string    Database name
  data.queries.[N].priority
    string    Priority of a job in the resource pool. The value can be 1, 2, 4, or 8 (rush, high, medium, or low).
  data.queries.[N].query_id
    string    Internal query_id used for statement execution
  data.queries.[N].query_band
    string    Job type, which can be set using the guc parameter query_band. The default value is a null string.
  data.queries.[N].job_name
    string    The value is obtained from the query_band field. The position is 0.
  data.queries.[N].job_inst
    string    The value is obtained from the query_band field. The position is 1.
  data.queries.[N].user_name
    string    Username used for connecting to the backend
  data.queries.[N].application_name
    string    Name of the application that is connected to the backend.
  data.queries.[N].client_address
    string    IP address of the client connected to this backend.
  data.queries.[N].client_hostname
    string    Host name of the client.
  data.queries.[N].client_port
    string    TCP port number used by a client to communicate with the backend
  data.queries.[N].start_time
    integer    Time when a statement starts to be executed
  data.queries.[N].block_time
    integer    Block time before the statement is executed. The unit is ms.
  data.queries.[N].duration
    integer    Duration that a statement has been executed. The unit is ms.
  data.queries.[N].estimate_total_time
    integer    Estimated execution time of a statement. The unit is ms.
  data.queries.[N].estimate_left_time
    integer    Estimated remaining time of statement execution. The unit is ms.
  data.queries.[N].resource_pool
    string    Resource pool used by the user
  data.queries.[N].control_group
    string    Cgroup used by the statement.
  data.queries.[N].min_peak_memory
    integer    Minimum memory peak of a statement across all DNs. The unit is MB.
  data.queries.[N].max_peak_memory
    integer    Maximum memory peak of a statement across all DNs. The unit is MB.
  data.queries.[N].average_peak_memory
    integer    Average memory usage during statement execution. The unit is MB.
  data.queries.[N].memory_skew_percent
    integer    Memory usage skew of a statement among DNs.
  data.queries.[N].estimate_memory
    integer    Estimated memory used by a statement. The unit is MB.
  data.queries.[N].spill_info
    string    Information about the statement spilling to disks on all DNs.
  data.queries.[N].min_spill_size
    integer    Minimum spilled data among all DNs when a spill occurs, in MB. The default value is 0.
  data.queries.[N].max_spill_size
    integer    Maximum spilled data among all DNs when a spill occurs, in MB. The default value is 0.
  data.queries.[N].average_spill_size
    integer    Average spilled data among all DNs when a spill occurs, in MB. The default value is 0.
  data.queries.[N].spill_skew_percent
    integer    DN spill skew.
  data.queries.[N].min_dn_time
    integer    Minimum execution time of a statement across all DNs. The unit is ms.
  data.queries.[N].max_dn_time
    integer    Minimum execution time of a statement across all DNs. The unit is ms.
  data.queries.[N].average_dn_time
    integer    Average execution time of a statement across all DNs. The unit is ms.
  data.queries.[N].dntime_skew_percent
    integer    Execution time skew of a statement among DNs.
  data.queries.[N].min_cpu_time
    integer    Minimum CPU time of a statement across all DNs. The unit is milliseconds.
  data.queries.[N].max_cpu_time
    integer    Maximum CPU time of a statement across all DNs. The unit is milliseconds.
  data.queries.[N].total_cpu_time
    integer    Total CPU time of a statement across all DNs. The unit is milliseconds.
  data.queries.[N].cpu_skew_percent
    integer    CPU time skew of a statement among DNs.
  data.queries.[N].average_peak_iops
    integer    Average IOPS peak of a statement across all DNs. It is counted by ones in a column-store table and by ten thousands in a row-store table.
  data.queries.[N].iops_skew_percent
    integer    I/O skew of a statement among DNs.
  data.queries.[N].max_peak_iops
    integer    Maximum IOPS peak of a statement across all DNs. It is counted by ones in a column-store table and by ten thousands in a row-store table.
  data.queries.[N].min_peak_iops
    integer    Minimum IOPS peak of a statement across all DNs. It is counted by ones in a column-store table and by ten thousands in a row-store table.
  data.queries.[N].query_plan
    string    Query plan
  data.queries.[N].query_status
    string    Real-time running status (active, idle, idle in transaction, idle in transaction(aborted), fastpath function call, disabled) of the current query statement.
  data.queries.[N].wlm_status
    string    Running status (pending, running, finished, aborted, active, unknown) of the current query statement in the resource pool.
  data.queries.[N].wlm_attrib
    string    Statement attribute (ordinary, simple, complicated, internal)
  data.queries.[N].system_query
    boolean    Whether a query is a system query
  data.queries.[N].backend_start
    integer    Time when this process was started, that is, when the client connected to the server
  data.queries.[N].elapsed_time
    integer    Execution time so far.
  data.queries.[N].curr_xact_start
    integer    Time when the current transaction was started (NULL if no transactions are active). If the current query is the first of its transaction, the value of this column is the same as that of the query_start column.
  data.queries.[N].state_change
    integer    Time when the status was changed in the previous time
  data.queries.[N].query_start
    integer    Time when a statement starts to be executed
  data.queries.[N].query_elapsed_time
    integer    Actual execution duration of the statement, in seconds.
  data.status.average_query_waiting_time
    number    Average query wait time
  data.status.average_time_consumption_of_queries
    number    Average query duration
  data.status.average_time_consumption_of_sessions
    number    Average session duration
  data.status.queries_count
    integer    Number of records to be queried.
  data.status.session_count
    integer    Sessions
  count
    integer    Total records
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": 0,
  "count": 1,
  "data": {
    "queries": [
      {
        "application_name": "workload",
        "average_dn_time": 0,
        "average_peak_iops": 0,
        "average_peak_memory": 0,
        "average_spill_size": 0,
        "backend_start": 1698998138,
        "block_time": 0,
        "client_address": "",
        "client_hostname": "",
        "client_port": "",
        "control_group": "",
        "cpu_skew_percent": 0,
        "ctime": 1699062726000,
        "curr_xact_start": 1699062726,
        "db_name": "postgres",
        "dntime_skew_percent": 0,
        "duration": 0,
        "elapsed_time": 64585,
        "enqueue": "",
        "estimate_left_time": 0,
        "estimate_memory": 0,
        "estimate_total_time": 0,
        "inst_name": "cn_5002",
        "iops_skew_percent": 0,
        "job_inst": "",
        "job_name": "",
        "lane": "fast",
        "max_cpu_time": 0,
        "max_dn_time": 0,
        "max_peak_iops": 0,
        "max_peak_memory": 0,
        "max_spill_size": 0,
        "memory_skew_percent": 0,
        "min_cpu_time": 0,
        "min_dn_time": 0,
        "min_peak_iops": 0,
        "min_peak_memory": 0,
        "min_spill_size": 0,
        "pid": "140535026615872",
        "priority": null,
        "query": "WLM fetch collect info from data nodes",
        "query_band": "",
        "query_elapsed_time": -1,
        "query_id": "145522562959854219",
        "query_plan": null,
        "query_start": 1698998142,
        "query_status": "active",
        "resource_pool": "default_pool",
        "spill_info": "",
        "spill_skew_percent": 0,
        "start_time": 0,
        "state_change": 1698998142,
        "system_query": true,
        "total_cpu_time": 0,
        "user_name": "Ruby",
        "virtual_cluster_id": 0,
        "waiting": false,
        "warning": "",
        "wlm_attrib": "ordinary",
        "wlm_status": "active"
      }
    ],
    "status": {
      "average_query_waiting_time": 0,
      "average_time_consumption_of_queries": 48799.8,
      "average_time_consumption_of_sessions": 51297.58,
      "queries_count": 19,
      "session_count": 19
    }
  },
  "msg": "OK"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
