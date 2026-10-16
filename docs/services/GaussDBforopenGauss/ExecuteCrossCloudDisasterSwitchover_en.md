# ExecuteCrossCloudDisasterSwitchover

This API is used to switch roles of primary and DR instances. The request can be submitted by either the primary instance or DR instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3.5/{{project_id}}/instances/{{instance_id}}/disaster-recovery/switchover`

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
    required    string    body    **Definition**:
    DR type.
    **Constraints**:
    N/A
    **Range**:
    stream: streaming DR.
    **Default Value**:
    N/A
  --post_process_config
    optional    string    body    **Definition**:
    Whether to support self-healing upon a switchover failure. If this parameter is left empty, self-healing is not supported by default.
    **Constraints**:
    This parameter is only available for streaming DR in quorum mode and the DB engine version is V2.0-8.200 or later in a DR task.
    **Range**:
    AUTO: Self-healing is supported.  MANUAL: Self-healing is not supported.
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud GaussDBforopenGauss ExecuteCrossCloudDisasterSwitchover --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ExecuteCrossCloudDisasterSwitchover --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "disaster_type": "value",
    "post_process_config": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ExecuteCrossCloudDisasterSwitchover --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**:
    Job ID. This parameter is returned only when your instance is billed at a pay-per-use basis.
    **Range**:
    N/A
  order_id
    string    **Definition**:
    Order ID. This parameter is returned only when your instance is billed at a yearly/monthly basis.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "8bf0175e-562e-45f6-942a-2e2c72c577d7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
