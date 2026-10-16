# ShowPluginTemplate

This API is used to obtain details about a specified plug-in template. This API is used when you need to query the configuration, functions, or usage of a specific plug-in template. Before using this API, ensure that the plug-in template exists and you have the required permission. After the query, the details of the specified plug-in template are returned, including the configuration parameters and function description of the template, helping you develop and manage plug-ins. If the plug-in template does not exist or you do not have the access permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/plugintemplates/{{plugintemplate_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --plugintemplate_name
    required    string    path    **Definition**: Plug-in template name.
    **Constraints**: N/A
    **Range**
    - **gpu-driver**: GPU driver plug-in template
    - **npu-driver**: NPU driver plug-in template
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ShowPluginTemplate --cli-profile=profileName --project_id=value --plugintemplate_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**: API version.
    **Range**:
    - **v1**
  kind
    string    **Definition**: Resource type.
    **Range**:
    - **PluginTemplate**: plugin template
  metadata.name
    string    **Definition**: Name of the plugin template.
    **Range**: N/A
  metadata.annotations.{*}
    string    Plugin template annotations in the format of key-value pairs.
  spec.type
    string    Plugin template type. Options:
    - **npu-river**: NPU driver
    - **gpu-driver**: GPU driver
  spec.description
    string    **Definition**: Description of the plugin template.
    **Range**: N/A
  spec.versions.{*}.version
    string    Version number of the plugin template.
  spec.versions.{*}.creationTimestamp
    string    Creation time.
  spec.versions.{*}.inputs
    object    Plugin installation parameters.
  spec.versions.{*}.translate
    object    Translation information used by the GUI.
  spec.versions.{*}.description
    string    Version description.
  spec.versions.{*}.detail
    string    Version description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v1",
  "kind": "PluginTemplate",
  "metadata": {
    "name": "npu-driver"
  },
  "spec": {
    "description": "npu driver",
    "type": "npuDriver",
    "versions": {}
  }
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ModelArts.50005101",
  "error_msg": "Plugintemplate {name} not found."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
