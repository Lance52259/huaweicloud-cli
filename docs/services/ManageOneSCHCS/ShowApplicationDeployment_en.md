# ShowApplicationDeployment

Query details about an application deployment.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/{{application_id}}/deployments/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud ManageOneSCHCS ShowApplicationDeployment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ShowApplicationDeployment --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud ManageOneSCHCS ShowApplicationDeployment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
