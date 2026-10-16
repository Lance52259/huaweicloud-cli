# ModifyHotPlug

Enable or disable CPU or memory hot adding of an ECS.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/orchestration/v3.0/fcecs/servers/{{server_id}}/flavor-info`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --server_id
    required    string    path    Indicates the ECS ID.
  --cloud_infra_id
    optional    string    body    Indicates the ID of the Cloud Resource Pool.
  --cpu_hot_plug
    optional    integer    body    Indicates whether to enable or disable CPU hot adding. Value 1 indicates that CPU hot adding is to be enabled. Value 0 indicates that CPU hot adding is to be disabled.This parameter and the mem_hot_plug parameter cannot be set at the same time.
  --mem_hot_plug
    optional    integer    body    Indicates whether to enable or disable memory hot adding. Value 1 indicates that memory hot adding is to be enabled. Value 0 indicates that CPU hot adding is to be disabled.
```

## Examples

1. Run `hcloud ManageOneSCHCS ModifyHotPlug --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyHotPlug --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "cpu_hot_plug": 1,
    "mem_hot_plug": 1
  },
  "path": {
    "server_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyHotPlug --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "9525bccd-163c-418d-897d-478d3b86f436"
}
```

## Common Error Codes

No built-in error code data for this service.
