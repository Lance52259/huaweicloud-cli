# ListRealTimeSessionsUseOpsTunnel

This API is used to query real-time sessions of a DB instance through the emergency channel.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/real-time-session-use-ops-tunnel`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --component_id
    required    string    body    **Definition**：
    Component ID.
    **Constraints**：
    Only the ID of a CN or DN (primary or standby) component deployed on the node specified by node_id is allowed.
    **Range**：
    N/A
    **Default Value**:
    N/A
  --node_id
    required    string    body    **Definition**：
    Node ID.
    **Constraints**：
    This API is suitable only for nodes with CNs or DNs (primary or standby DNs).
    **Range**：
    N/A
    **Default Value**：
    N/A
  --query_info.client_ip
    optional    string    body    **Definition**：
    IP address of the client.
    **Constraints**：
    N/A
    **Range**：
    N/A
    **Default Value**：
    N/A
  --query_info.database_name
    optional    string    body    **Definition**：
    Database name.
    **Constraints**：
    N/A
    **Range**：
    N/A
    **Default Value**：
    N/A
  --query_info.user_name
    optional    string    body    **Definition**：
    Username.
    **Constraints**：
    N/A
    **Range**：
    N/A
    **Default Value**：
    N/A
  --support_local
    optional    boolean    body    **Definition**:
    Whether to display local sessions.
    **Constraints**:
    N/A
    **Range**:
    - true: Display local sessions.
    - false: Do not display local sessions.
    
    **Default Value**:
    false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListRealTimeSessionsUseOpsTunnel --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListRealTimeSessionsUseOpsTunnel --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "component_id": "52c25e148a4a48c293b66ca95565719cno14",
    "node_id": "cn_5001",
    "query_info": {
      "client_ip": "11.10.0.96",
      "database_name": "db1",
      "user_name": "user1"
    },
    "support_local": false
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListRealTimeSessionsUseOpsTunnel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sessions.[N].session_id
    string    **Definition**：
    Session ID.
    **Range**：
    N/A
  sessions.[N].pid
    string    **Definition**：
    Thread ID.
    **Range**：
    N/A
  sessions.[N].unique_sql_id
    string    **Definition**：
    SQL ID.
    **Range**：
    N/A
  sessions.[N].database_name
    string    **Definition**：
    Database name.
    **Range**：
    N/A
  sessions.[N].client_ip
    string    **Definition**：
    IP address of the client.
    **Range**：
    N/A
  sessions.[N].user_name
    string    **Definition**：
    Username.
    **Range**：
    N/A
  sessions.[N].wait
    string    **Definition**：
    Whether to wait.
    **Range**：
    N/A
  sessions.[N].block_session
    string    **Definition**：
    Blocked session ID.
    **Range**：
    N/A
  sessions.[N].wait_event
    string    **Definition**：
    Wait event.
    **Range**：
    N/A
  sessions.[N].state
    string    **Definition**：
    Status.
    **Range**：
    N/A
  sessions.[N].query_runtime
    string    **Definition**：
    Statement execution duration.
    **Range**：
    N/A
  sessions.[N].query
    string    **Definition**：
    SQL text.
    **Range**：
    N/A
  sessions.[N].back_end_start
    integer    **Definition**：
    Start time of the session.
    **Range**：
    N/A
  sessions.[N].transaction_start
    integer    **Definition**：
    Start time of the transaction.
    **Range**：
    N/A
  sessions.[N].query_start
    integer    **Definition**：
    Start time of the statement.
    **Range**：
    N/A
  sessions.[N].application_name
    string    **Definition**：
    Application name.
    **Range**：
    N/A
  sessions.[N].exec_time
    string    **Definition**：
    Session duration, in seconds.
    **Range**：
    N/A
  sessions.[N].trans_num
    string    **Definition**：
    Number of transactions.
    **Range**：
    N/A
  sessions.[N].rollback_num
    string    **Definition**：
    Number of rollbacks.
    **Range**：
    N/A
  sessions.[N].sql_num
    string    **Definition**：
    Number of SQL statements.
    **Range**：
    N/A
  sessions.[N].client_port
    string    **Definition**：
    TCP port number that the client uses for communication with the backend (–1 if a Unix socket is used).
    **Range**：
    N/A
  sessions.[N].server_port
    string    **Definition**:
    TCP port number that the server uses for communication (-1 if a Unix socket is used).
    **Range**:
    N/A
  sessions.[N].query_id
    string    **Definition**：
    Query statement ID.
    **Range**：
    N/A
  sessions.[N].transaction_time_cost
    string    **Definition**：
    Duration of the last transaction executed by the current user.
    **Range**：
    N/A
  sessions.[N].trace_id
    string    **Definition**：
    Trace ID specified by the driver, which is used to identify a request of an application.
    **Range**：
    N/A
  sessions.[N].global_session_id
    string    **Definition**：
    ID of the last global session executed by the current user.
    **Range**：
    N/A
  sessions.[N].top_transaction_id
    string    **Definition**：
    ID of the last top-level transaction executed by the current user.
    **Range**：
    N/A
  sessions.[N].current_transaction_id
    string    **Definition**：
    ID of the last transaction executed by the current user.
    **Range**：
    N/A
  sessions.[N].xlog_quantity_pretty
    string    **Definition**：
    Amount of Xlogs used by the last transaction executed by the current user, in readable format.
    **Range**：
    N/A
  sessions.[N].wait_status
    string    **Definition**：
    Waiting status of the instance thread.
    **Range**：
    N/A
  sessions.[N].lwt_id
    string    **Definition**：
    Lightweight thread ID of the instance.
    **Range**：
    N/A
  sessions.[N].thread_name
    string    **Definition**：
    Instance thread name.
    **Range**：
    N/A
  sessions.[N].lock_mode
    string    **Definition**：
    Lock wait mode of the instance.
    **Range**：
    N/A
  sessions.[N].parent_session_id
    string    **Definition**：
    Parent session ID of the instance.
    **Range**：
    N/A
  sessions.[N].smp_id
    string    **Definition**：
    Concurrent thread ID of the instance.
    **Range**：
    N/A
  sessions.[N].lock_tag
    string    **Definition**：
    Information about the lock that the instance thread is waiting to obtain.
    **Range**：
    N/A
  sessions.[N].component_name
    string    **Definition**：
    Component name.
    **Range**：
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sessions": [
    {
      "application_name": "gsql",
      "back_end_start": 1690448618645,
      "block_session": "",
      "client_ip": "23.100.74.131",
      "database_name": "postgres",
      "exec_time": "97",
      "pid": "140623987341056",
      "query": "select pg_sleep(100);",
      "query_runtime": "00:00:22.641774",
      "query_start": 1690448618689,
      "rollback_num": "0",
      "session_id": "725",
      "sql_num": "0",
      "state": "active",
      "trans_num": "0",
      "transaction_start": 1690448618689,
      "unique_sql_id": "3545025713",
      "user_name": "root",
      "wait": "f",
      "wait_event": "none"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
