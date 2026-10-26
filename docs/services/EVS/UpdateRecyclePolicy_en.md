# UpdateRecyclePolicy

This API is used to update the recycle bin policy.

- Service: EVS (EVS)
- API Version: v2
- Request: `PUT /v3/{{project_id}}/recycle-bin-volumes/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keep_time
    optional    integer    body    **Definition**
    The retention period (days) of disks in the recycle bin before they are permanently deleted.
    **Constraints**
    N/A
    **Range**
    1–365
    **Default Value**
    7
  --switch
    optional    boolean    body    **Definition**
    The recycle bin switch.
    **Constraints**
    N/A
    **Range**
    - **true**: enables the recycle bin.
    - **false**: disables the recycle bin.
    **Default Value**
    N/A
  --threshold_time
    optional    integer    body    **Definition**
    The minimum number of days that must pass after a disk was created before it can be moved to the recycle bin upon deletion.
    **Constraints**
    N/A
    **Range**
    1–1000
    **Default Value**
    7
```

## Examples

```bash
hcloud EVS UpdateRecyclePolicy --cli-profile=profileName --project_id=value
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
