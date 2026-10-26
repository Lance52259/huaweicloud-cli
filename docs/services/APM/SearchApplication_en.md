# SearchApplication

This API is used to search for components, environments, and Agents in a region.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/apm-service/app-mgr/search`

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
    required    integer    body    Page number.
  --region
    required    string    body    Region name.
  --keyword
    optional    string    body    Keyword used for search.
  --page_size
    optional    integer    body    Number of records on each page.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM SearchApplication --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM SearchApplication --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "business_id": 1,
    "keyword": "value",
    "page": 1,
    "page_size": 1,
    "region": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM SearchApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_info_list": [
    {
      "app_id": 2,
      "app_name": "application_name",
      "disable_count": 1,
      "env_id": 1,
      "env_name": "beta",
      "offline_count": 1,
      "online_count": 2
    }
  ],
  "app_info_map": {
    "additionalProp1": {
      "app_id": 0,
      "app_name": "string",
      "disable_count": 0,
      "env_id": 0,
      "env_name": "string",
      "offline_count": 0,
      "online_count": 0
    },
    "additionalProp2": {
      "app_id": 0,
      "app_name": "string",
      "disable_count": 0,
      "env_id": 0,
      "env_name": "string",
      "offline_count": 0,
      "online_count": 0
    },
    "additionalProp3": {
      "app_id": 0,
      "app_name": "string",
      "disable_count": 0,
      "env_id": 0,
      "env_name": "string",
      "offline_count": 0,
      "online_count": 0
    }
  },
  "app_total_count": 4
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
