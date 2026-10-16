# SetDisasterRecoverySettings

Configuring DR Switchover for an Instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/disaster-recovery/settings`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --disaster_recovery_settings.[N].instance_id
    optional    string    body    **Definition**
    Instance ID, which can be obtained by calling the API described in Querying Instances and Details. If you do not have an instance, call the API described in Creating an Instance to create one.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --disaster_recovery_settings.[N].switchover_ratio
    optional    integer    body    **Definition**
    Percentage of faulty nodes to be taken over
    **Constraints**
    The value ranges from 50 to 100 in increments of 10.
    **Range**
    50
    60
    70
    80
    90
    100
    **Default Value**
    100
  --disaster_recovery_settings.[N].sync_delay
    optional    integer    body    **Definition**
    Data synchronization delay of the DR instance, in seconds. If the synchronization delay between the DR instance and the primary instance exceeds this value, no DR switchover will be triggered. By default, the delay is not checked.
    **Constraints**
    If this parameter is specified, the minimum value is 10s.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud GaussDBforNoSQL SetDisasterRecoverySettings --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "successed_instance_ids": [
    "d74162b942604190b991d1c39772a66ain06",
    "e74162b942604190b991d1c39772a66ain06"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
