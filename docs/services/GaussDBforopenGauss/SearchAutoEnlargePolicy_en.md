# SearchAutoEnlargePolicy

This API is used to query storage autoscaling policies of a DB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/auto-enlarge-policy`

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
hcloud GaussDBforopenGauss SearchAutoEnlargePolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  switch_option
    boolean    **Definition**:
    Whether to enable or disable storage autoscaling.
    **Constraints**:
    N/A
    **Range**:
    true: Storage autoscaling is enabled.  false: Storage autoscaling is disabled.
    **Default Value**:
    N/A
  limit_volume_size
    integer    **Definition**:
    Maximum storage capacity (GB) allowed for autoscaling.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  min_volume_size
    integer    **Definition**:
    Minimum storage (GB) that can be automatically scaled to.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  max_volume_size
    integer    **Definition**:
    Maximum storage (GB) that can be automatically scaled to.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  trigger_available_percent
    integer    **Definition**:
    Percentage of available storage (%). The storage will be automatically scaled up if the available storage drops to or below the value of this parameter.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  percents.[N]
    array<integer>    **Definition**:
    Percentages of available storage that you can choose from (%).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  step_size
    integer    **Definition**:
    Scaling step when the storage is scaled by fixed size (GB).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  step_percent
    integer    **Definition**:
    Scaling step when the storage is scaled by percentage (%).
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
  "limit_volume_size": 200,
  "max_volume_size": 240,
  "min_volume_size": 160,
  "percents": [
    20,
    25,
    50
  ],
  "step_percent": null,
  "step_size": 200,
  "switch_option": true,
  "trigger_available_percent": 20
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
