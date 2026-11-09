# ExecuteCrossCloudDisasterSwitchover

This API is used to switch roles of primary and DR instances. The request can be submitted by either the primary instance or DR instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3.5/{{project_id}}/instances/{{instance_id}}/disaster-recovery/switchover`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ExecuteCrossCloudDisasterSwitchover --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ExecuteCrossCloudDisasterSwitchover --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "disaster_type": "stream",
    "post_process_config": "AUTO"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ExecuteCrossCloudDisasterSwitchover --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
