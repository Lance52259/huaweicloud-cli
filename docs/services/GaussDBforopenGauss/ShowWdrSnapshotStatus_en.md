# ShowWdrSnapshotStatus

This API is used to query WDR Snapshot status.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/wdr-snapshot/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ShowWdrSnapshotStatus --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**：
    WDR Snapshot status. Its value is case-insensitive.
    **Range**：
    - ON：WDR Snapshot is enabled.
    - OFF：WDR Snapshot is disabled.
  start_time
    string    **Definition**：
    Earliest time when a snapshot is generated. The format is yyyy-mm-dd hh:mm:ss timezone. timezone indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +08. If no snapshots are generated, the value is left blank.
    **Range**：
    N/A
  end_time
    string    **Definition**：
    Latest time when a snapshot is generated. The format is yyyy-mm-dd hh:mm:ss timezone. timezone indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +08. If no snapshots are generated, the value is left blank.
    **Range**：
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "end_time": "2024-02-27 12:31:40.153449+08",
  "start_time": "2024-02-23 16:31:16.309938+08",
  "status": "ON"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
