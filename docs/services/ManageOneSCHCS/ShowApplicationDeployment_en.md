# ShowApplicationDeployment

Query details about an application deployment.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/{{application_id}}/deployments/{{id}}`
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
    required    string    path    Indicates the ID of the application deployment.
  --time_zone
    optional    string    query    Indicates the time zone of the user.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ShowApplicationDeployment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ShowApplicationDeployment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "application_id": "value",
    "id": "value"
  },
  "query": {
    "time_zone": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ShowApplicationDeployment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_id": "8DD7A8D55BE137A6974F5781617B514E",
  "create_at": "1587197508808",
  "description": "",
  "graph_content": "{\"graph_info\":[{\"type\":\"standard.CircleStart\",\"position\":{\"x\":190,\"y\":220},\"id\":1,\"text\":\"Start\"},{\"type\":\"standard.CircleEnd\",\"position\":{\"x\":800,\"y\":220},\"id\":2,\"text\":\"End\"},{\"type\":\"CustomLink\",\"source\":{\"id\":1,\"direction\":\"right\"},\"target\":{\"id\":\"c7013241-755a-47de-96dd-2d76bd11a09d\",\"direction\":\"\"}},{\"type\":\"CustomLink\",\"source\":{\"id\":\"c7013241-755a-47de-96dd-2d76bd11a09d\",\"direction\":\"top\"},\"target\":{\"id\":2,\"direction\":\"\"},\"status\":\"success\"},{\"type\":\"standard.Circle\",\"position\":{\"x\":469,\"y\":231},\"id\":\"c7013241-755a-47de-96dd-2d76bd11a09d\",\"taskCode\":\"task0\",\"text\":\"Execute-2919\"}],\"flow_info\":{\"task0\":{\"name\":\"Execute-2919\",\"id\":\"c7013241-755a-47de-96dd-2d76bd11a09d\",\"success\":[],\"error\":[],\"target\":{\"source_type\":\"ecs\",\"value\":[{\"id\":\"3B3BCB9AA9113E84840459142DF68C3D\",\"name\":\"ecs-chenyanjia-0414-0001\"}]},\"module_id\":\"9DC8C506120733A4AC72D8854E2208D7\",\"module_name\":\"Module 1\",\"type\":\"implement\",\"executive_user\":null,\"script\":{\"script_language\":\"python\",\"script_content\":\"print(\\\"start\\\")\"},\"input_params\":[],\"output_params\":[]}}}",
  "id": "70a18212-d387-4787-99dc-425e0ee74c16",
  "input_params": "[]",
  "latest_execute_info": {
    "end_at": null,
    "executor": null,
    "start_at": null,
    "status": "INIT"
  },
  "name": "test-dep1",
  "output_params": "[]",
  "update_at": "1587197508808",
  "user_id": "a7c309286c514e32807aa03ade688151"
}
```

## Common Error Codes

No built-in error code data for this service.
