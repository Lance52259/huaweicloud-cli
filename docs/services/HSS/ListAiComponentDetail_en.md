# ListAiComponentDetail

This API is used to query details about an AI component.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/ai-component/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --catalogue
    required    string    query    **Definition**
    AI component type.
    **Constraints**
    N/A
    **Range**
    - **app**: application
    - **tool**: tool
    
    **Default Value**
    N/A
  --category
    required    string    query    **Definition**
    Asset Type
    **Constraints**
    N/A
    **Range**
    - **host**: server asset
    - **container**: container asset
    **Default Value**
    host
  --ai_application
    optional    string    query    **Definition**
    AI application name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --ai_tool
    optional    string    query    **Definition**
    AI tool name
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --container_id
    optional    string    query    **Definition**
    Container ID
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --container_name
    optional    string    query    **Definition**
    Container name
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --first_scan_time
    optional    integer    query    **Definition**
    First scan time, in milliseconds.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    N/A
  --host_id
    optional    string    query    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --image_name
    optional    string    query    **Definition**
    Image name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --installation_path
    optional    string    query    **Definition**
    Installation path.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 512 characters.
    **Default Value**
    N/A
  --latest_scan_time
    optional    integer    query    **Definition**
    Latest scan time, in ms
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --server_ip
    optional    string    query    **Definition**
    If **category** is set to **host**, the value indicates the server IP address.
    If **category** is set to **container**, the value indicates the node IP address.
    If **category** is set to **serverless**, the value indicates the instance IP address.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --server_name
    optional    string    query    **Definition**
    If **category** is set to **host**, the value indicates the server name.
    If **category** is set to **container**, the value indicates the node name.
    If **category** is set to **serverless**, the value indicates the instance name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --type
    optional    string    query    **Definition**
    AI application type
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  --version
    optional    string    query    **Definition**
    AI version.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 32 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListAiComponentDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAiComponentDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ai_application": "value",
    "ai_tool": "value",
    "catalogue": "value",
    "category": "value",
    "container_id": "value",
    "container_name": "value",
    "first_scan_time": 1,
    "host_id": "value",
    "image_name": "value",
    "installation_path": "value",
    "latest_scan_time": 1,
    "limit": 1,
    "offset": 1,
    "server_ip": "value",
    "server_name": "value",
    "type": "value",
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAiComponentDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of AI component details.
  data_list.[N].server_name
    string    **Definition**
    If **category** is set to **host**, the value indicates the server name.
    If **category** is set to **container**, the value indicates the node name.
    If **category** is set to **serverless**, the value indicates the instance name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].server_ip
    string    **Definition**
    If **category** is set to **host**, the value indicates the server IP address.
    If **category** is set to **container**, the value indicates the node IP address.
    If **category** is set to **serverless**, the value indicates the instance IP address.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].ai_application
    string    **Definition**
    AI application name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].ai_tool
    string    **Definition**
    AI tool name
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].type
    string    **Definition**
    AI application type
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].version
    string    **Definition**
    Version
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].startup_path
    string    **Definition**
    Specifies the application startup path.
    **Range**
    The value can contain 1 to 512 characters.
  data_list.[N].startup_time
    integer    **Definition**
    Application startup time
    **Range**
    Timestamp (millisecond)
  data_list.[N].install_path
    string    **Definition**
    Installation path.
    **Range**
    The value can contain 1 to 512 characters.
  data_list.[N].cmdline
    string    **Definition**
    Application startup command line
    **Range**
    The value can contain 1 to 512 characters.
  data_list.[N].first_scan_time
    integer    **Definition**
    First scan time.
    **Range**
    Timestamp (millisecond)
  data_list.[N].latest_scan_time
    integer    **Definition**
    Time of the last scan.
    **Range**
    Timestamp (millisecond)
  data_list.[N].container_name
    string    **Definition**
    Container name
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].container_id
    string    **Definition**
    Container ID
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].host_id
    string    **Definition**
    Server ID, which is used to view server details.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].pid
    integer    **Definition**
    PID
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].ppid
    integer    **Definition**
    PID of the parent process of the application process
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].user
    string    **Definition**
    User who runs the application
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].net_info.[N].listen_ip
    string    **Definition**
    IP address listened by the application process.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].net_info.[N].listen_protocol
    string    **Definition**
    Network protocol listened by the application process.
    **Range**
    - **tcp**: TCP protocol
    - **udp**: UDP protocol
  data_list.[N].net_info.[N].listen_port
    integer    **Definition**
    Port listened by the application process.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].net_info.[N].listen_status
    string    **Definition**
    Listening status of the application process.
    **Range**
    - **established**: The connection has been established.
    - **closed**: The connection has been closed.
    - **listening**: The connection is being listened.
    - **other**: The connection is in the intermediate state.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "server_name": "ecs_test"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
