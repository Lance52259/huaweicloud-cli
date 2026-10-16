# ModifyBaseInfo

Modify the name and description of the ECS.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/orchestration/v3.0/fcecs/servers/{{server_id}}/base-info`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --region
    required    string    header    Indicates a region.
  --X-Language
    optional    string    header    Indicates a language information.
  --server_id
    required    string    path    Indicates the ECS ID.
  --cloud_infra_id
    optional    string    body    Indicates a Cloud Resource Pool ID.
  --description
    optional    string    body    Indicates the ECS description. Angle brackets (<>) are not allowed. The value can contain 0 to 255 bytes. A Chinese character occupies three bytes. The name and description cannot be empty at the same time.
  --name
    optional    string    body    Indicates the ECS name. The value can contain 1 to 64 characters. Only Chinese characters, letters, digits, underscores (_), hyphens (-), and spaces are allowed. The name and description cannot be empty at the same time.
```

## Examples

1. Run `hcloud ManageOneSCHCS ModifyBaseInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyBaseInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "description": "value",
    "name": "value"
  },
  "path": {
    "server_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyBaseInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "95as5bccd-163c-418d-897d-478d3b86asd36"
}
```

## Common Error Codes

No built-in error code data for this service.
