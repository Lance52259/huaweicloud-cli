# ListWaitEvent

This API is used to query wait events on a database instance node.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/wait-event-list`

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
  --limit
    optional    integer    body    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    The value cannot be negative.
    **Range**:
    [1,100]
    **Default Value**:
    10
  --node_id
    optional    string    body    **Definition**:
    Node ID. This parameter is available only for nodes with CNs or DNs (primary or standby DNs) deployed.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --offset
    optional    integer    body    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**:
    The value must be a non-negative integer.
    **Range**:
    N/A
    **Default Value**:
    0: The query starts from the first data record.
  --order_fields.[N].[N]
    optional    array<string>    body    **Definition**:
    Sorting fields.
    Internally represented as List<String>, where the first element specifies the field to sort by, and the second element indicates the sort order.
    **Constraints**:
    N/A
  --system
    optional    boolean    body    **Definition**:
    Whether to query data of system users.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --wait_event_query_info.block_count
    optional    string    body    **Definition**:
    Number of sessions that block the current session.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --wait_event_query_info.block_session_id
    optional    string    body    **Definition**:
    ID of the session that blocks the current session.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --wait_event_query_info.database_name
    optional    string    body    **Definition**:
    Database name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --wait_event_query_info.query_id
    optional    string    body    **Definition**:
    SQL query ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --wait_event_query_info.session_id
    optional    string    body    **Definition**:
    Session ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --wait_event_query_info.state
    optional    string    body    **Definition**:
    Overall state of the session.
    **Constraints**:
    N/A
    **Range**:
    -active：The backend is executing a query.
    -idle：The backend is waiting for a new client command.
    -idle in transaction：The backend is in a transaction, but there is no statement being executed in the transaction.
    -fastpath function call：The backend is executing a fast-path function.
    -disabled：This state is displayed if track_activities is disabled in the backend.
    **Default Value**:
    N/A
  --wait_event_query_info.unique_sql_id
    optional    string    body    **Definition**:
    Unique SQL statement ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --wait_event_query_info.user_name
    optional    string    body    **Definition**:
    Username.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --wait_event_query_info.wait_event
    optional    string    body    **Definition**:
    Wait event.
    For details, see the wait_event field in "Developer Guide" > "System Catalogs and System Views" > "System Views" > "Other System Views" > "PG_THREAD_WAIT_STATUS".
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --wait_event_query_info.wait_status
    optional    string    body    **Definition**:
    Wait status.
    For details, see the wait_status field in "Developer Guide" > "System Catalogs and System Views" > "System Views" > "Other System Views" > "PG_THREAD_WAIT_STATUS".
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --wait_event_query_info.waiting
    optional    string    body    **Definition**:
    Whether it is in the waiting state.
    **Constraints**:
    N/A
    **Range**:
    -t: yes
    -f: no
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListWaitEvent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListWaitEvent --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "limit": 0,
    "node_id": "1fafb3b79c4b41cdb2f8ecd90a80ba5eno14",
    "offset": 10,
    "order_fields": [
      {}
    ],
    "system": false,
    "wait_event_query_info": {
      "block_count": 35,
      "block_session_id": 139933937362640,
      "database_name": "core",
      "query_id": 53432423,
      "session_id": 139933937362688,
      "state": "",
      "unique_sql_id": 324123423,
      "user_name": "admin",
      "wait_event": "ShmemIndexLock",
      "wait_status": "wait cmd",
      "waiting": "t"
    }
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
hcloud GaussDBforopenGauss ListWaitEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**:
    Total number of wait events.
    **Range**:
    N/A
  rows.[N].session_id
    string    **Definition**:
    Session ID.
    **Range**:
    N/A
  rows.[N].pid
    string    **Definition**:
    Thread ID.
    **Range**:
    N/A
  rows.[N].wait_event
    string    **Definition**:
    Wait event.
    For details, see the wait_event field in "Developer Guide" > "System Catalogs and System Views" > "System Views" > "Other System Views" > "PG_THREAD_WAIT_STATUS".
    **Range**:
    N/A
  rows.[N].wait_status
    string    **Definition**:
    Wait status.
    For details, see the wait_status field in "Developer Guide" > "System Catalogs and System Views" > "System Views" > "Other System Views" > "PG_THREAD_WAIT_STATUS".
    **Range**:
    N/A
  rows.[N].database_name
    string    **Definition**:
    Database.
    **Range**:
    N/A
  rows.[N].user_name
    string    **Definition**:
    Username.
    **Range**:
    N/A
  rows.[N].client_addr
    string    **Definition**:
    Client address.
    **Range**:
    N/A
  rows.[N].client_port
    string    **Definition**:
    TCP port number used by a client to communicate with the backend.
    **Range**:
    N/A
  rows.[N].session_time
    string    **Definition**:
    Session duration, in seconds.
    **Range**:
    N/A
  rows.[N].xact_start
    string    **Definition**:
    Session start time.
    **Range**:
    N/A
  rows.[N].transaction_time
    string    **Definition**:
    Transaction duration, in seconds.
    **Range**:
    N/A
  rows.[N].query_start
    string    **Definition**:
    Query start time.
    **Range**:
    N/A
  rows.[N].state_change
    string    **Definition**:
    Time when state was last changed.
    **Range**:
    N/A
  rows.[N].query_time
    string    **Definition**:
    Query duration, in seconds.
    **Range**:
    N/A
  rows.[N].backend_start
    string    **Definition**:
    Session start time.
    **Range**:
    N/A
  rows.[N].waiting
    string    **Definition**:
    Whether to wait for a lock.
    **Range**:
    N/A
  rows.[N].lockmode
    string    **Definition**:
    Lock mode (awaiting acquisition).
    **Range**:
    N/A
  rows.[N].block_sessionid
    string    **Definition**:
    ID of a blocked session.
    **Range**:
    N/A
  rows.[N].block_count
    string    **Definition**:
    Number of blocked sessions.
    **Range**:
    N/A
  rows.[N].unique_sql_id
    string    **Definition**:
    Normalized SQL ID.
    **Range**:
    N/A
  rows.[N].query_id
    string    **Definition**:
    Query ID.
    **Range**:
    N/A
  rows.[N].query
    string    **Definition**:
    SQL text.
    **Range**:
    N/A
  rows.[N].current_xid
    string    **Definition**:
    Current transaction ID.
    **Range**:
    N/A
  rows.[N].top_xid
    string    **Definition**:
    Top-level transaction ID.
    **Range**:
    N/A
  rows.[N].xlog_quantity
    string    **Definition**:
    Amount of Xlogs currently used by a transaction, in bytes.
    **Range**:
    N/A
  rows.[N].state
    string    **Definition**:
    Overall state of the session.
    **Range**:
    -active：The backend is executing a query.
    -idle：The backend is waiting for a new client command.
    -idle in transaction：The backend is in a transaction, but there is no statement being executed in the transaction.
    -fastpath function call：The backend is executing a fast-path function.
    -disabled：This state is displayed if track_activities is disabled in the backend.
  rows.[N].application_name
    string    **Definition**:
    Application name.
    **Range**:
    N/A
  rows.[N].connection_info
    string    **Definition**:
    Connection information.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rows": [
    {
      "application_name": "application name",
      "backend_start": "1725842790",
      "block_count": "30",
      "block_sessionid": "324324234",
      "client_addr": "172.122.130.11",
      "client_port": "50856",
      "connection_info": "{\"driver_name\":\"libpq\",\"driver_version\":\"(GaussDB Kernel 505.2.1 build 22cc96d0) compiled at 2024-11-27 02:07:13 commit 10063 last mr 20829 release\"}",
      "current_xid": "32434234",
      "database_name": "core",
      "lockmode": "table lock",
      "pid": "34234233",
      "query": "select pg_sleep(300);",
      "query_id": "32432423",
      "query_start": "1725842790",
      "query_time": "300",
      "session_id": "23412432",
      "session_time": "300",
      "state": "active",
      "state_change": "1725842790",
      "top_xid": "32432432",
      "transaction_time": "300",
      "unique_sql_id": "23432423",
      "user_name": "root",
      "wait_event": "ShmemIndexLock",
      "wait_status": "relation",
      "waiting": "f",
      "xact_start": "1725842790",
      "xlog_quantity": "142344343"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
