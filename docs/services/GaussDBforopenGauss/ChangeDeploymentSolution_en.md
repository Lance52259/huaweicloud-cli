# ChangeDeploymentSolution

This API is used to change the deployment form of an instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/deployment/solution`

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
  --availability_zone
    required    string    body    **Definition**:
    AZ ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --solution
    required    string    body    **Definition**:
    Deployment model.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --logger_az
    optional    string    body    **Definition**:
    Logger AZ.
    **Constraints**:
    This parameter is mandatory for deployment forms with logger nodes, such as logger.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --master_az
    optional    string    body    **Definition**:
    Primary AZ.
    **Constraints**:
    If left blank, the current primary AZ is used by default.
    **Range**:
    N/A
    **Default Value**:
    Current primary AZ of the instance.
```

## Examples

1. Run `hcloud GaussDBforopenGauss ChangeDeploymentSolution --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ChangeDeploymentSolution --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "availability_zone": "value",
    "logger_az": "value",
    "master_az": "value",
    "solution": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ChangeDeploymentSolution --cli-profile=profileName --cli-jsonInput=request.json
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
  "job_id": "9cb66b27111669609799e022d08d6c3a"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
