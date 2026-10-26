# ShowMySqlProxySlowLogList

Query the database proxy slow log information list.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/slow-log`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Description**：
    
    Language type.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - en-us
    - zh-cn
    
    **Default**：
    
    en-us。
  --instance_id
    required    string    path    **Description**：
    
    Instance ID, which is the unique identifier of an instance.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --proxy_id
    required    string    path    **Description**：
    
    Database proxy ID, which is the unique identifier of a database proxy.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --end_time
    required    integer    query    **Description**：
    
    Query end time, in milliseconds.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --start_time
    required    integer    query    **Description**：
    
    Query start time, in milliseconds.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --line_num
    optional    string    query    **Description**：
    
    Start record ID for each query. Not required for the first query. For subsequent queries, pass the line_num from the return value to obtain dynamically loaded data.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --per_page
    optional    integer    query    **Description**：
    
    Number of items per page.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    10。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ShowMySqlProxySlowLogList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ShowMySqlProxySlowLogList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  },
  "query": {
    "end_time": 1,
    "line_num": "value",
    "per_page": 1,
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ShowMySqlProxySlowLogList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "lts_slow_log_enabled": "on",
  "slow_log_column": [
    "source_ip",
    "desc_ip",
    "user",
    "reaction_time",
    "trace_id",
    "sql",
    "start_time",
    "end_time",
    "line_num"
  ],
  "slow_log_list": [
    {
      "desc_ip": "192.168.6.206",
      "end_time": "1706011861305",
      "line_num": "1706011859304000000",
      "reaction_time": "2001",
      "source_ip": "192.168.7.152",
      "sql": "select sleep(2)",
      "start_time": "1706011859304",
      "trace_id": "f2502f168040000",
      "user": "root"
    }
  ],
  "slow_log_query_time": "500",
  "support_switch_lts_slow_log": true,
  "total_count": "1"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
