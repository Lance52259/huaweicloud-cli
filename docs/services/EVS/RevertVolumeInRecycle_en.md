# RevertVolumeInRecycle

This API is used to recover a disk from the recycle bin.

- Service: EVS (EVS)
- API Version: v2
- Request: `POST /v3/{{project_id}}/recycle-bin-volumes/{{volume_id}}/revert`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --volume_id
    required    string    path    **Definition**
    The disk ID.
    You can call the [Querying Details About All EVS Disks](evs_04_2006.xml) API to obtain the disk ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud EVS RevertVolumeInRecycle --cli-profile=profileName --project_id=value --volume_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
