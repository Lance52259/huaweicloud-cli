# CheckTrainingExperiment

This API is used to check whether the training experiment name is duplicate before training experiment creation.
This API is used when you need to verify whether the custom experiment name already exists. Before using this API, ensure that you have the permission to create experiments. After the query, the system returns the result of whether the experiment name is duplicate. If you do not have the permission to perform operations, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-experiment-names`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --experiment_name
    required    string    query    **Definition**: Experiment name.
    **Constraints**: The value can contain at most 64 characters. Special characters are not allowed.
    **Range**: N/A
    **Default Value**: N/A
  --workspace_id
    optional    string    query    **Definition**: Workspace ID. [For details about how to obtain the ID, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc).
    **Constraints**: There must be a workspace in use.
    **Range**: N/A
    **Default Value**: **0**
```

## Examples

```bash
hcloud ModelArts CheckTrainingExperiment --cli-profile=profileName --project_id=value --experiment_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_duplicate
    boolean    **Definition**: Specifies whether the value is duplicate.
    **Constraints**: N/A
    **Range**
    - **true** (duplicate)
    - **false** (not duplicate)
    **Default Value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_duplicate": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
