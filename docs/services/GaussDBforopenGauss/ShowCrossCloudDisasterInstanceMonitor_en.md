# ShowCrossCloudDisasterInstanceMonitor

This API is used to query instance DR status after a DR relationship is established.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.5/{{project_id}}/instances/{{instance_id}}/disaster-recovery/monitor`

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
  --disaster_type
    optional    string    query    **Definition**:
    DR type.
    **Constraints**:
    N/A
    **Range**:
    stream: streaming DR.
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ShowCrossCloudDisasterInstanceMonitor --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    **Definition**:
    DB instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  status
    string    **Definition**:
    Enterprise project status.
    **Constraints**:
    N/A
    **Range**:
    1: enabled  2: disabled
    **Default Value**:
    N/A
  rpo
    string    **Definition**:
    Recovery point objective (RPO).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  rto
    string    **Definition**:
    Recovery time objective (RTO).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  rpo_threshold
    string    **Definition**:
    RPO threshold.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  rto_threshold
    string    **Definition**:
    RTO threshold.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  switchover_progress
    string    **Definition**:
    Primary/standby switchover progress. The value is a percentage, for example, 40%.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  failover_progress
    string    **Definition**:
    DR failover progress. The value is a percentage, for example, 40%.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failover_progress": "",
  "instance_id": "b3692282395340c5b5421ecf3d7bd6adin14",
  "rpo": "0",
  "rpo_threshold": "10",
  "rto": "0",
  "rto_threshold": "900",
  "status": "archive",
  "switchover_progress": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
