# ListProductActions

Querying the Product Action List


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/product/v3.0/support-actions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    required    integer    query    Indicates the number of pages range 1 to 999.
  --start
    required    integer    query    Indicates the page number range 1 to 999999.
  --action
    optional    string    query    Indicates the product action.
  --region_id
    optional    string    query    Region ID。
  --service_type
    optional    string    query    Indicates the service type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListProductActions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListProductActions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "action": "value",
    "limit": 1,
    "region_id": "value",
    "service_type": "value",
    "start": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListProductActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "actions": [
    {
      "action": "apply",
      "action_name": "{\"en_US\":\"apply\",\"zh_CN\":\"apply\"}",
      "region_id": "cn-gloable-1",
      "service_type": "ecs"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
