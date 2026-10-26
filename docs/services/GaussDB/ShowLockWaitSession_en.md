# ShowLockWaitSession

This API is used to query lock wait sessions by node ID and session ID.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/process/lock-wait`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --node_id
    required    string    path    **Definition**
    Node ID.
    
    To obtain this value, see [Querying Details of a DB Instance](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlInstanceInfoUnifyStatus.html).
    **Constraints**
    N/A
    **Range**
    The value contains 36 characters. Only letters and digits are allowed.
    **Default Value**
    N/A
  --pid
    required    integer    query    **Definition**
    Process ID of the session.
    
    To obtain this value, see [Querying User Session Threads on a Node](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListTaurusDbNodeProcesses.html).
    
    **Constraints**
    It cannot be left blank.
    **Range**
    A positive integer
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowLockWaitSession --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowLockWaitSession --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  },
  "query": {
    "pid": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowLockWaitSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  abnormal_root_cause.abnormal_type
    string    **Definition**
    Exception type.
    **Range**
    **LOCK_WAIT**: lock wait
  abnormal_root_cause.lock_root_cause.locked_pid
    integer    **Definition**
    ID of the locked session.
    **Range**
    N/A
  abnormal_root_cause.lock_root_cause.locked_sql
    string    **Definition**
    SQL statement being executed by the locked session.
    **Range**
    N/A
  abnormal_root_cause.lock_root_cause.wait_seconds
    integer    **Definition**
    Wait duration, in seconds.
    **Range**
    N/A
  abnormal_root_cause.lock_root_cause.lock_db
    string    **Definition**
    Database where the lock is located.
    **Range**
    N/A
  abnormal_root_cause.lock_root_cause.lock_table
    string    **Definition**
    Table where the lock is located.
    **Range**
    N/A
  abnormal_root_cause.lock_root_cause.lock_index
    string    **Definition**
    Index where the lock is located.
    **Range**
    N/A
  abnormal_root_cause.lock_root_cause.lock_mode
    string    **Definition**
    Lock mode.
    **Range**
    - **IX**: table-level exclusive lock
    - **X,REC_NOT_GAP**: exclusive record lock
    - **X,GAP**: gap lock
    - **X**: row-level exclusive lock
  abnormal_root_cause.lock_root_cause.lock_data
    string    **Definition**
    Identifier of the locked data row.
    **Range**
    N/A
  abnormal_root_cause.lock_root_cause.blocker_pid
    integer    **Definition**
    Blocking session ID.
    **Range**
    N/A
  abnormal_root_cause.lock_root_cause.blocker_state
    string    **Definition**
    Blocking transaction status.
    **Range**
    - RUNNING
    - LOCK WAIT
    - ROLLING BACK
    - COMMITTING
  abnormal_root_cause.lock_root_cause.blocker_age
    integer    **Definition**
    Blocking transaction duration, in seconds.
    **Range**
    N/A
  abnormal_root_cause.lock_root_cause.blocker_rows_locked
    integer    **Definition**
    Number of rows locked by the blocking session.
    **Range**
    N/A
  abnormal_root_cause.lock_root_cause.blocker_rows_modified
    integer    **Definition**
    Number of rows modified by the blocking session.
    **Range**
    N/A
  abnormal_root_cause.lock_root_cause.blocker_current_sql.[N]
    array<string>    **Definition**
    List of SQL statements being executed by the blocking session.
  abnormal_root_cause.lock_root_cause.blocker_host
    string    **Definition**
    Blocking host.
    **Range**
    N/A
  abnormal_root_cause.lock_root_cause.blocker_command
    string    **Definition**
    Blocking command.
    **Range**
    N/A
  abnormal_root_cause.lock_root_cause.blocker_thread_id
    integer    **Definition**
    Blocking thread ID.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "abnormal_root_cause": {
    "abnormal_type": "LOCK_WAIT",
    "lock_root_cause": {
      "blocker_age": 300,
      "blocker_command": "Sleep",
      "blocker_current_sql": [
        "UPDATE t_lock_test SET val = 'middle' WHERE id = 3"
      ],
      "blocker_host": "192.168.1.100:54321",
      "blocker_pid": 4834469,
      "blocker_rows_locked": 20,
      "blocker_rows_modified": 1,
      "blocker_state": "LOCK WAIT",
      "blocker_thread_id": 20,
      "lock_data": "12",
      "lock_db": "test",
      "lock_index": "30",
      "lock_mode": "X,REC_NOT_GAP",
      "lock_table": "table1",
      "locked_pid": 483563,
      "locked_sql": "UPDATE t_lock_test SET val = 'leaf' WHERE id = 2",
      "wait_seconds": 20
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
