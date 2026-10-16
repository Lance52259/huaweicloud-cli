# ModifyVolumeInfo

Modify name of a single EVS disk.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcevs/volumes/{{volume_id}}`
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
  --volume_id
    required    string    path    Indicates the ID of an EVS disk.
  --cloud_infra_id
    required    string    body    Indicates a Cloud Resource Pool ID.
  --name
    required    string    body    Indicates the EVS disk name. The value can be a string of 1 to 64 characters, including letters, digits, underscores (_), and hyphens (-).
```

## Examples

1. Run `hcloud ManageOneSCHCS ModifyVolumeInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyVolumeInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "name": "value"
  },
  "path": {
    "volume_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyVolumeInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
