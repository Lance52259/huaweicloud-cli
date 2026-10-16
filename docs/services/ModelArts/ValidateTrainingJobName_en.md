# ValidateTrainingJobName

This API is used to check whether the name of a training job to be created on ModelArts is duplicated.
This API applies to the following scenario: When you need to create a training job, you can use this API to check whether the training job name already exists. A new training job can be created only when its name does not exist.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-job-names`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_name
    required    string    query    **Definition**: Training job name.
    **Constraints**: The value can contain 1 to 64 characters. Letters, digits, underscores (_), and hyphens (-) are allowed.
    **Range**: N/A
    **Default Value**: N/A
  --workspace_id
    optional    string    query    **Definition**: Workspace ID. For details, see [[Querying the Workspace List](ListWorkspace.xml)](tag:hc,hk). If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: 0.
```

## Examples

```bash
hcloud ModelArts ValidateTrainingJobName --cli-profile=profileName --project_id=value --job_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_duplicate
    boolean    Indicates whether the training job name is duplicated. true indicates that the name already exists, and false indicates that the name does not exist.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_duplicate": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
