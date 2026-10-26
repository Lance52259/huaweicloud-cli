# UpdateDDos

Updating Anti-DDoS Defense Policies

- Service: AntiDDoS (AntiDDoS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/antiddos/{{floating_ip_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --floating_ip_id
    required    string    path    ID corresponding to the EIP of a user
  --ip
    optional    string    query    ip
  --app_type_id
    required    integer    body    应用类型ID，可选取值:
    - 0
    - 1
  --cleaning_access_pos_id
    required    integer    body    Position ID of access limit during cleaning. The value ranges from 1 to 8 and 33 to 36.
  --enable_L7
    required    boolean    body    whetHer l7 defense has been enabled
  --http_request_pos_id
    required    integer    body    Position ID of number of HTTP requests. The value ranges from 1 to 15 and 33 to 36.
  --traffic_pos_id
    required    integer    body    Position ID of traffic. The value ranges from 1 to 9 and 33 to 36.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AntiDDoS UpdateDDos/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AntiDDoS UpdateDDos/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_type_id": 1,
    "cleaning_access_pos_id": 1,
    "enable_L7": true,
    "http_request_pos_id": 1,
    "traffic_pos_id": 1
  },
  "path": {
    "floating_ip_id": "value",
    "project_id": "value"
  },
  "query": {
    "ip": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AntiDDoS UpdateDDos/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Internal error code
  error_msg
    string    Internal error description
  task_id
    string    ID of a task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "10000000",
  "error_msg": "The task has been received and is being handled",
  "task_id": "59385d2a-6266-4d3a-9122-a228c530f557"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
