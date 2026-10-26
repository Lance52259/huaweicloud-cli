# ListApplicationDeployments

Query the application deployment list. You can implement pagination query and set criteria to filter data.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/{{application_id}}/deployments`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --application_id
    required    string    path    Indicates the application ID.
  --id
    optional    string    query    Indicates the ID of the application deployment, supporting fuzzy query.
  --limit
    optional    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 50. The default value is 10.
  --name
    optional    string    query    Indicates the ID of the application deployment, supporting fuzzy query.
  --start
    optional    string    query    Indicates the start position for the pagination query.The default value is 0.
  --status
    optional    string    query    Indicates the application deployment status. Only exact query is supported. Valid values is INIT, DEPLOYING, FINISHED, STOPPING, STOPPED, ABNORMAL
  --time_zone
    optional    string    query    Indicates the time zone of the user.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListApplicationDeployments --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListApplicationDeployments --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "id": "value",
    "limit": "value",
    "name": "value",
    "start": "value",
    "status": "value",
    "time_zone": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListApplicationDeployments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "actual_total": 1,
  "deployments": [
    {
      "app_id": "8DD7A8D55BE137A6974F5781617B514E",
      "create_at": "1587197508808",
      "description": "",
      "graph_content": null,
      "id": "70a18212-d387-4787-99dc-425e0ee74c16",
      "input_params": null,
      "latest_execute_info": {
        "end_at": null,
        "executor": null,
        "start_at": null,
        "status": "INIT"
      },
      "name": "test-dep1",
      "output_params": null,
      "update_at": "1587197508808",
      "user_id": "a7c309286c514e32807aa03ade688151"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
