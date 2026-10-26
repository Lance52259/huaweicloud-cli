# ListAddedToAppResources

Query all resources that can be added to an application.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/basic-resource`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListAddedToAppResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAddedToAppResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListAddedToAppResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
