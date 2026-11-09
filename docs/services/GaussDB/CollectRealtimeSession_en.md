# CollectRealtimeSession

This API is used to collect all real-time session information of an instance up to the current time.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/realtime-session`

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
    
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowMysqlInstanceList.html).
    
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
    
    The value contains 36 characters, starting with a UUID and ending with **no07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --command
    optional    string    body    **Definition**
    
    Command type of a real-time session.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **Sleep**: idle connection
    - **Query**: executing a query
    - **Connect**: establishing a connection
    - **Init DB**: switching the database
    - **Field List**: retrieving the list of table fields
    - **Processlist**: viewing the session list
    
    **Default Value**
    
    N/A
  --db
    optional    string    body    **Definition**
    
    Database of a real-time session.
    To obtain this value, see [Querying Database Users](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlDatabaseUser.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --filter
    optional    string    body    **Definition**
    
    Type of real-time sessions to be collected.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **slow**: slow sessions
    - **active**: active sessions
    - **total**: total sessions
    - **long**: long-running transaction sessions
    
    **Default Value**
    
    total
  --host
    optional    string    body    **Definition**
    
    Host of a real-time session.
    To obtain this value, see [Querying Database Users](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlDatabaseUser.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --slow_process_threshold
    optional    integer    body    **Definition**
    
    Slow session threshold, in seconds.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    1–86400
    
    **Default Value**
    
    10
  --sort_dir
    optional    string    body    **Definition**
    
    Sorting direction of a real-time session.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **desc**: descending order
    - **asc**: ascending order
    
    **Default Value**
    
    asc
  --sort_key
    optional    string    body    **Definition**
    
    Sorting column of a real-time session.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **id**: session ID
    - **state_duration**: state duration
    - **trx_executed_time**: transaction duration
    - **trx_id**: transaction ID
    - **trx_lock_duration**: transaction lock wait duration
    - **trx_lock_rows**: number of rows locked by a transaction
    - **trx_lock_tables**: number of tables locked by a transaction
    - **trx_update_rows**: number of rows updated by a transaction
    
    **Default Value**
    
    id
  --sql_key
    optional    string    body    **Definition**
    
    SQL statement of a real-time session.
    You can log in to the console, choose **DBA Assistant** > **Sessions**, and obtain this value from the session list.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --user
    optional    string    body    **Definition**
    
    User of a real-time session.
    To obtain this value, see [Querying Database Users](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlDatabaseUser.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CollectRealtimeSession --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CollectRealtimeSession --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "command": "string",
    "db": "string",
    "filter": "string",
    "host": "string",
    "slow_process_threshold": 0,
    "sort_dir": "string",
    "sort_key": "string",
    "sql_key": "string",
    "user": "string"
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB CollectRealtimeSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  request_id
    string    **Definition**
    
    ID of the task for collecting all real-time session information.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "request_id": "realtime_session-300d998f-9b07-40b5-957f-f69dfa2e22f4-225b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
