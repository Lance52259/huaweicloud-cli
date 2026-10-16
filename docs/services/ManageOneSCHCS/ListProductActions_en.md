# ListProductActions

Querying the Product Action List


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/product/v3.0/support-actions`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud ManageOneSCHCS ListProductActions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListProductActions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud ManageOneSCHCS ListProductActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
