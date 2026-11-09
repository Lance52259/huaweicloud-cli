# ListTransaction

This API is used to query real-time transactions of a database instance node.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/transactions/list`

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
    required    string    body    **Definition**:
    Component ID. Only CNs or DNs of the non-log type are supported.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --node_id
    required    string    body    **Definition**:
    Node ID. Only CNs or DNs of the non-log type are supported.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    body    **Definition**:
    Start page number of the transactions in the query result.
    **Constraints**:
    N/A
    **Range**:
    [1,100]
    **Default Value**:
    10
  --offset
    optional    integer    body    **Definition**:
    Start page number of the transactions in the query result.
    **Constraints**:
    N/A
    **Range**:
    [0,2^31-1]
    **Default Value**:
    0: The query starts from the first data record.
  --transaction_query_info.client_addrs.[N]
    optional    array<string>    body    **Definition**:
    IP address of the client that initiated the transaction request.
    **Constraints**:
    N/A
  --transaction_query_info.datnames.[N]
    optional    array<string>    body    **Definition**:
    Database name.
    **Constraints**:
    N/A
  --transaction_query_info.exec_time
    optional    string    body    **Definition**:
    Transaction execution duration, in seconds.
    **Constraints**:
    N/A
    **Range**:
    The value must be a non-negative integer.
    **Default Value**:
    0
  --transaction_query_info.usenames.[N]
    optional    array<string>    body    **Definition**:
    Username.
    **Constraints**:
    N/A
  --transaction_query_info.xlog_quantity
    optional    string    body    **Definition**:
    Size of a transaction Xlog, in bytes.
    **Constraints**:
    N/A
    **Range**:
    The value must be a non-negative integer.
    **Default Value**:
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListTransaction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListTransaction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "component_id": "dn_6001",
    "limit": 10,
    "node_id": "42cbf784585e419d9eb33c005f4ced94no14",
    "offset": 0,
    "transaction_query_info": {
      "client_addrs": [
        {}
      ],
      "datnames": [
        {}
      ],
      "exec_time": 1000,
      "usenames": [
        {}
      ],
      "xlog_quantity": 999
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
hcloud GaussDBforopenGauss ListTransaction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**:
    Number of queried transactions.
    **Range**:
    N/A
  rows.[N].sessionid
    integer    **Definition**:
    Transaction ID.
    **Range**:
    N/A
  rows.[N].pid
    integer    **Definition**:
    Thread ID.
    **Range**:
    N/A
  rows.[N].query_id
    integer    **Definition**:
    SQL query ID.
    **Range**:
    N/A
  rows.[N].datname
    string    **Definition**:
    Database.
    **Range**:
    N/A
  rows.[N].client_addr
    string    **Definition**:
    IP address of the client that initiated the transaction request.
    **Range**:
    N/A
  rows.[N].client_port
    integer    **Definition**:
    Port number of the client that initiated the transaction request.
    **Range**:
    N/A
  rows.[N].usename
    string    **Definition**:
    Username.
    **Range**:
    N/A
    **Range**:
    N/A
  rows.[N].query
    string    **Definition**:
    SQL query statement.
    **Range**:
    N/A
  rows.[N].backend_start
    string    **Definition**:
    Session start time.
    **Range**:
    N/A
  rows.[N].xact_start
    string    **Definition**:
    Transaction start time.
    **Range**:
    N/A
  rows.[N].application_name
    string    **Definition**:
    Application name.
    **Range**:
    N/A
  rows.[N].state
    string    **Definition**:
    Transaction status.
    **Range**:
    N/A
  rows.[N].state_change
    string    **Definition**:
    Transaction status change time.
    **Range**:
    N/A
  rows.[N].query_start
    string    **Definition**:
    Query start time.
    **Range**:
    N/A
  rows.[N].waiting
    string    **Definition**:
    Lock waiting.
    **Range**:
    N/A
  rows.[N].unique_sql_id
    integer    **Definition**:
    Normalized SQL ID.
    **Range**:
    N/A
  rows.[N].top_xid
    string    **Definition**:
    Top-level transaction ID.
    **Range**:
    N/A
  rows.[N].current_xid
    string    **Definition**:
    Current transaction ID.
    **Range**:
    N/A
  rows.[N].exec_time
    string    **Definition**:
    Transaction execution duration.
    **Range**:
    N/A
  rows.[N].xlog_quantity
    integer    **Definition**:
    Number of Xlogs.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rows": [
    {
      "application_name": "gsql",
      "backend_start": "2023-12-11 15:10:21.553063+08",
      "client_addr": "127.0.0.1",
      "client_port": 60256,
      "current_xid": "0",
      "datname": "postgres",
      "exec_time": "232",
      "pid": 140625211029248,
      "query": "start transaction isolation level repeatable read;",
      "query_id": 0,
      "query_start": "2023-12-11 15:10:29.671267+08",
      "sessionid": 25347,
      "state": "idle in transaction",
      "state_change": "2023-12-11 15:10:29.671345+08",
      "top_xid": "0",
      "unique_sql_id": 0,
      "usename": "root",
      "waiting": "f",
      "xact_start": "2023-12-11 15:10:29.671267+08",
      "xlog_quantity": 0
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
