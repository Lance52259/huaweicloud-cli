# DeleteModel

This interface is used to delete an AI application based on the AI application ID. When cascade is set to true, the AI application specified by the AI application ID and other AI applications with the same name but different versions as the specified AI application are deleted. By default, only the AI application corresponding to the current AI application ID is deleted.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/models/{{model_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --model_id
    required    string    path    ID of the AI application to be deleted.
  --cascade
    optional    boolean    query    Indicates whether to perform cascading deletion. The default value is false, indicating that only the model with the specified model ID is deleted. If this parameter is set to true, the model specified by the model ID is deleted, and all models with the same name but different versions as the specified model are deleted. A maximum of 20 models can be deleted at a time. Excess models are not deleted.
```

## Examples

```bash
hcloud ModelArts DeleteModel --cli-profile=profileName --project_id=value --model_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  delete_success_list.[N]
    array<string>    ID list of models successfully deleted
  delete_failed_list.[N].error_msg
    string    Error message of the model deletion failure
  delete_failed_list.[N].error_code
    string    Error code of the model deletion failure
  delete_failed_list.[N].model_id
    string    ID of a model that fails to be deleted
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "delete_failed_list": [
    {
      "error_code": "ModelArts.3009",
      "error_msg": "Failed to delete model because the model (759645d9-3672-4db1-bb6d-49ed58b84e10) has been used to deploy a service.",
      "model_id": "e527d311-a947-46da-a6e0-66c49945dfaa"
    }
  ],
  "delete_success_list": [
    "10eb0091-887f-4839-9929-cbc884f1e20e"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
