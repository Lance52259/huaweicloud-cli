# SwitchKmsTde

This API is used to enable transparent data encryption (TDE) for an instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/kms-tde/switch`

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
  --kms_project_name
    required    string    body    **Definition**:
    Name of a resource space, where you can view the ID of the KMS master key used by GaussDB for transparent data encryption.  To obtain the value, see [Obtaining a Project ID](#EN-US_TOPIC_0000001977546678).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --kms_tde_key_id
    required    string    body    **Definition**:
    ID of the KMS master key. Obtain the key ID by referring to [Querying KMS Keys](#EN-US_TOPIC_0000002470119125).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --kms_tde_status
    required    string    body    **Definition**:
    Status of TDE.
    **Constraints**:
    N/A
    **Range**:
    on: It is enabled.
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud GaussDBforopenGauss SwitchKmsTde --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss SwitchKmsTde --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "kms_project_name": "value",
    "kms_tde_key_id": "value",
    "kms_tde_status": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss SwitchKmsTde --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**:
    ID of the job for creating an instance.  This parameter is returned only when pay-per-use instances are created.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "6a4ace47839542ff8415207697574a60"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
