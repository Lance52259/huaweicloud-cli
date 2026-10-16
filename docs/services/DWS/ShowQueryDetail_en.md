# ShowQueryDetail

This API is used to query SQL execution information.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/dms/queries/{{query_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --query_id
    required    string    path    Query ID
  --ctime
    optional    integer    query    Collection time
```

## Examples

```bash
hcloud DWS ShowQueryDetail --cli-profile=profileName --project_id=value --cluster_id=value --query_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    integer    Response code
  msg
    string    Response message
  data.virtual_cluster_id
    integer    Virtual cluster ID
  data.ctime
    integer    Collection time
  data.pid
    string    Session ID
  data.inst_name
    string    Instance name
  data.waiting
    boolean    Whether the backend is currently waiting on a lock. If yes, the value is true.
  data.enqueue
    string    Resource status in workload management
  data.warning
    string    Warnings related to SQL self-diagnosis and tuning
  data.query
    string    Query statement
  data.lane
    string    Fast or slow lane.
  data.db_name
    string    Database name
  data.priority
    string    Priority of a job in the resource pool. The value can be 1, 2, 4, or 8 (rush, high, medium, or low).
  data.query_id
    string    Internal query_id used for statement execution
  data.query_band
    string    Job type, which can be set using the guc parameter query_band. The default value is a null string.
  data.job_name
    string    The value is obtained from the query_band field. The position is 0.
  data.job_inst
    string    The value is obtained from the query_band field. The position is 1.
  data.user_name
    string    Username used for connecting to the backend
  data.application_name
    string    Name of the application that is connected to the backend.
  data.client_address
    string    IP address of the client connected to this backend.
  data.client_hostname
    string    Host name of the client.
  data.client_port
    string    TCP port number used by a client to communicate with the backend
  data.start_time
    integer    Time when a statement starts to be executed
  data.block_time
    integer    Block time before the statement is executed. The unit is ms.
  data.duration
    integer    Duration that a statement has been executed. The unit is ms.
  data.estimate_total_time
    integer    Estimated execution time of a statement. The unit is ms.
  data.estimate_left_time
    integer    Estimated remaining time of statement execution. The unit is ms.
  data.resource_pool
    string    Resource pool used by the user
  data.control_group
    string    Cgroup used by the statement.
  data.min_peak_memory
    integer    Minimum memory peak of a statement across all DNs. The unit is MB.
  data.max_peak_memory
    integer    Maximum memory peak of a statement across all DNs. The unit is MB.
  data.average_peak_memory
    integer    Average memory usage during statement execution. The unit is MB.
  data.memory_skew_percent
    integer    Memory usage skew of a statement among DNs.
  data.estimate_memory
    integer    Estimated memory used by a statement. The unit is MB.
  data.spill_info
    string    Information about the statement spilling to disks on all DNs.
  data.min_spill_size
    integer    Minimum spilled data among all DNs when a spill occurs, in MB. The default value is 0.
  data.max_spill_size
    integer    Maximum spilled data among all DNs when a spill occurs, in MB. The default value is 0.
  data.average_spill_size
    integer    Average spilled data among all DNs when a spill occurs, in MB. The default value is 0.
  data.spill_skew_percent
    integer    DN spill skew.
  data.min_dn_time
    integer    Minimum execution time of a statement across all DNs. The unit is ms.
  data.max_dn_time
    integer    Minimum execution time of a statement across all DNs. The unit is ms.
  data.average_dn_time
    integer    Average execution time of a statement across all DNs. The unit is ms.
  data.dntime_skew_percent
    integer    Execution time skew of a statement among DNs.
  data.min_cpu_time
    integer    Minimum CPU time of a statement across all DNs. The unit is milliseconds.
  data.max_cpu_time
    integer    Maximum CPU time of a statement across all DNs. The unit is milliseconds.
  data.total_cpu_time
    integer    Total CPU time of a statement across all DNs. The unit is milliseconds.
  data.cpu_skew_percent
    integer    CPU time skew of a statement among DNs.
  data.average_peak_iops
    integer    Average IOPS peak of a statement across all DNs. It is counted by ones in a column-store table and by ten thousands in a row-store table.
  data.iops_skew_percent
    integer    I/O skew of a statement among DNs.
  data.max_peak_iops
    integer    Maximum IOPS peak of a statement across all DNs. It is counted by ones in a column-store table and by ten thousands in a row-store table.
  data.min_peak_iops
    integer    Minimum IOPS peak of a statement across all DNs. It is counted by ones in a column-store table and by ten thousands in a row-store table.
  data.query_plan
    string    Query plan
  data.query_status
    string    Real-time running status (active, idle, idle in transaction, idle in transaction(aborted), fastpath function call, disabled) of the current query statement.
  data.wlm_status
    string    Running status (pending, running, finished, aborted, active, unknown) of the current query statement in the resource pool.
  data.wlm_attrib
    string    Statement attribute (ordinary, simple, complicated, internal)
  data.system_query
    boolean    Whether a query is a system query
  data.backend_start
    integer    Time when this process was started, that is, when the client connected to the server
  data.elapsed_time
    integer    Execution time so far.
  data.curr_xact_start
    integer    Time when the current transaction was started (NULL if no transactions are active). If the current query is the first of its transaction, the value of this column is the same as that of the query_start column.
  data.state_change
    integer    Time when the status was changed in the previous time
  data.query_start
    integer    Time when a statement starts to be executed
  data.query_elapsed_time
    integer    Actual execution duration of the statement, in seconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": 0,
  "data": {
    "application_name": "workload",
    "average_dn_time": 0,
    "average_peak_iops": 0,
    "average_peak_memory": 0,
    "average_spill_size": 0,
    "backend_start": 0,
    "block_time": 0,
    "client_address": "",
    "client_hostname": "",
    "client_port": "",
    "control_group": "",
    "cpu_skew_percent": 0,
    "ctime": 1699062846000,
    "curr_xact_start": 0,
    "db_name": "postgres",
    "dntime_skew_percent": 0,
    "duration": 0,
    "elapsed_time": 0,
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
    "query_elapsed_time": 0,
    "query_id": "145522562959855061",
    "query_plan": "",
    "query_start": 0,
    "query_status": "active",
    "resource_pool": "default_pool",
    "spill_info": "",
    "spill_skew_percent": 0,
    "start_time": 0,
    "state_change": 0,
    "system_query": false,
    "total_cpu_time": 0,
    "user_name": "Ruby",
    "virtual_cluster_id": 0,
    "waiting": false,
    "warning": "",
    "wlm_attrib": "ordinary",
    "wlm_status": "active"
  },
  "msg": "OK"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
