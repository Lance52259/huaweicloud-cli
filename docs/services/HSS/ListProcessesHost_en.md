# ListProcessesHost

This API is used to query the list of servers or container hosts with the process.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/processes/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    optional    string    query    Type. The default value is host. The options are as follows:
    - host
    - container
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --host_ip
    optional    string    query    Server IP address
  --host_name
    optional    string    query    Server name
  --limit
    optional    integer    query    Number of records on each page
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned.
  --path
    optional    string    query    Process executable file path
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListProcessesHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListProcessesHost --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "path": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListProcessesHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of server statistics.
  data_list.[N].hash
    string    The SHA256 value of the path.
  data_list.[N].host_ip
    string    Server IP address
  data_list.[N].host_name
    string    Server name
  data_list.[N].launch_params
    string    Startup parameter
  data_list.[N].launch_time
    integer    Start time
  data_list.[N].process_path
    string    Path of the process execution file.
  data_list.[N].process_pid
    integer    PID of the process
  data_list.[N].run_permission
    string    File permission
  data_list.[N].container_id
    string    Container ID
  data_list.[N].container_name
    string    Container name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "container_id": "ce794b8a6071f5fd7e4d142dab7b36bedf2c7a4f6083fb82e5bbc82709b50018",
      "container_name": "hss_imagescan_W73V1WO6",
      "hash": "xxxxxx96a7ceb67731c0158xxxxxxff8456914d8275d221671d1190e888xxxxx",
      "host_ip": "192.168.0.1",
      "host_name": "ecs-euler-z00800211",
      "launch_params": "",
      "launch_time": 1673504622000,
      "process_path": "/CloudResetPwdUpdateAgent/bin/wrapper",
      "process_pid": 888,
      "run_permission": "rwx------"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
