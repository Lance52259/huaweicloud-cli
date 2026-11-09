# UpdateLogConfig

This API is used to update log configurations.

- Service: CFW (CFW)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/cfw/logs/configuration`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    required    string    body    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --lts_enable
    required    integer    body    Whether to enable LTS: **1** (yes), **0** (no).
  --lts_log_group_id
    required    string    body    Log Tank Service (LTS) log group ID, which can be obtained by calling the API for querying all the log groups of an account in LTS. Find the value in **log_groups.log_group_id** (The period [.] is used to separate different levels of objects).
  --lts_access_log_stream_enable
    optional    integer    body    Whether to enable the access control stream: **1** (yes), **0** (no).
  --lts_access_log_stream_id
    optional    string    body    Access control log stream ID, which can be obtained by calling the API for querying all the log streams in a specified log group in LTS. Find the value in **log_streams.log_stream_id** (The period [.] is used to separate different levels of objects).
  --lts_attack_log_stream_enable
    optional    integer    body    Whether to enable the attack log stream: **1** (yes), **0** (no).
  --lts_attack_log_stream_id
    optional    string    body    Attack log stream ID, which can be obtained by calling the API for querying all the log streams in a specified log group in LTS. Find the value in **log_streams.log_stream_id** (The period [.] is used to separate different levels of objects).
  --lts_flow_log_stream_enable
    optional    integer    body    Whether to enable the traffic log function: **1** (yes), **0** (no).
  --lts_flow_log_stream_id
    optional    string    body    Traffic log ID, which can be obtained by calling the API for querying all the log streams in a specified log group in LTS. Find the value in **log_streams.log_stream_id** (The period [.] is used to separate different levels of objects).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW UpdateLogConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW UpdateLogConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "fw_instance_id": "string",
    "lts_access_log_stream_enable": 0,
    "lts_access_log_stream_id": "string",
    "lts_attack_log_stream_enable": 0,
    "lts_attack_log_stream_id": "string",
    "lts_enable": 0,
    "lts_flow_log_stream_enable": 0,
    "lts_flow_log_stream_id": "string",
    "lts_log_group_id": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW UpdateLogConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    Return value for updating log configurations. Its value is a firewall ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "4e113415-7811-4bb3-bf5e-eb835953f7d4"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
