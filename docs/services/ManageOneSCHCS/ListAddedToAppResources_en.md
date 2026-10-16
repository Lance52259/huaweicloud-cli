# ListAddedToAppResources

Query all resources that can be added to an application.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/basic-resource`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_type
    required    string    query    Indicates the resource type(Please check this interface for specific values:/rest/application/v3.0/application-configs).
  --app_id
    optional    string    query    Indicates the app id(length is 32).
  --filter
    optional    string    query    Indicates the name of the parameter for filtering data(format is like {"name":"123", "id":123"}, needed encoding with url).
  --limit
    optional    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 100. The default value is 10.
  --project_id
    optional    string    query    Indicates the resource space id.
  --start
    optional    string    query    Indicates the start position for the pagination query.The default value is 0.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListAddedToAppResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAddedToAppResources --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "app_id": "value",
    "filter": "value",
    "limit": "value",
    "project_id": "value",
    "resource_type": "value",
    "start": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListAddedToAppResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "id": "64f74bf0-486c-4bfb-9f4a-71992addfcf1",
      "name": "resourceName",
      "service_id": "ecs"
    }
  ],
  "total": 10
}
```
### Error response example (HTTP 400)

```json
{
  "msg": "Error cause"
}
```

## Common Error Codes

No built-in error code data for this service.
