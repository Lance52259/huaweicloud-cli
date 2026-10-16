# FcVolumeAction

Attach an EVS disk to the cloud host or detach an EVS disk from the cloud host.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcevs/volumes/{{volume_id}}/action`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --volume_id
    required    string    path    Indicates the ID of an EVS disk.
  --action
    required    string    body    Indicates the operation type. The value can be attach, detach.
  --cloud_infra_id
    required    string    body    Indicates a Cloud Resource Pool ID.
  --vm_id.[N]
    required    array<string>    body    Indicates the ID of a cloud host.
```

## Examples

1. Run `hcloud ManageOneSCHCS FcVolumeAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS FcVolumeAction --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "cloud_infra_id": "value",
    "vm_id": [
      {}
    ]
  },
  "path": {
    "volume_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS FcVolumeAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "1111111111111"
}
```

## Common Error Codes

No built-in error code data for this service.
