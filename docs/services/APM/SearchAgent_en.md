# SearchAgent

This API is used to query all Agents of an application.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/apm-service/agent-mgr/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --business_id
    required    integer    body    Application ID.
  --page
    required    integer    body    Number of the page to be queried. Minimum: 1.
  --region
    required    string    body    Region name.
  --env_id
    optional    integer    body    Environment ID.
  --keyword
    optional    string    body    Keyword.
  --orderByStatus
    optional    string    body    Whether to sort data by collection status. If this parameter is left blank, data is not sorted by status. If this parameter is set to y, data is sorted by status.
  --page_size
    optional    integer    body    Maximum number of records displayed on each page.
  --status
    optional    string    body    Agent status.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM SearchAgent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM SearchAgent --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "business_id": 1,
    "env_id": 1,
    "keyword": "value",
    "orderByStatus": "value",
    "page": 1,
    "page_size": 1,
    "region": "value",
    "status": "online"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM SearchAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agent_info_list": [
    {
      "agent_version": "2.1.16",
      "app_name": "apm-data-deliver/cn-east-204",
      "business_id": null,
      "business_name": "LubanApm",
      "env_id": 1105,
      "host_name": "szv*******1",
      "instance_id": 5298,
      "instance_name": "default",
      "instance_status": 0,
      "ip_address": "*.*.*.*",
      "last_heartbeat": 1669684246000,
      "last_modify_time": 1667839085000,
      "last_modify_user_id": "70iWY********VHVd",
      "last_modify_user_name": "yWX",
      "register_time": 1657762671000
    }
  ],
  "disable_count": 0,
  "offline_count": 0,
  "online_count": 1,
  "total_count": 1,
  "total_page": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
