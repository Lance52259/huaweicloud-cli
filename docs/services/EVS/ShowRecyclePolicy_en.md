# ShowRecyclePolicy

This API is used to query the recycle bin policy.

- Service: EVS (EVS)
- API Version: v2
- Request: `GET /v3/{{project_id}}/recycle-bin-volumes/policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud EVS ShowRecyclePolicy --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  switch
    boolean    **Definition**
    The recycle bin switch.
    **Range**
    - **true**: The recycle bin is enabled.
    - **false**: The recycle bin is disabled.
  threshold_time
    integer    **Definition**
    The minimum number of days that must pass after a disk was created before it can be moved to the recycle bin upon deletion.
    **Range**
    1–1000
  keep_time
    integer    **Definition**
    The retention period (days) of disks in the recycle bin before they are permanently deleted.
    **Range**
    1–365
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keep_time": 7,
  "switch": true,
  "threshold_time": 7
}
```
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
