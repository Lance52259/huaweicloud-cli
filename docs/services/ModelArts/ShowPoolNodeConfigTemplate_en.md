# ShowPoolNodeConfigTemplate

This API is used to obtain the structure definition and parameter specifications of a node configuration template. It is used when you need to view the template structure of custom node configurations (such as parameter fields, verification rules, and example values), verify whether the configuration template complies with specifications, or select a configuration template, you can use this API to obtain the template metadata (such as parameter description, type restriction, and dependency). Before using this API, ensure that the target configuration template has been registered with the system and is accessible, you have the permissions to view the template, and the system configuration management service functions properly. After the query operation is complete, the system returns complete definitions of the template, including the parameter list, version number, and update time. The query operation does not affect the template content or node configuration. If the template is not registered, you do not have sufficient permissions, or the system service is abnormal, an error message (for example, "404 Not Found", "403 Forbidden", or "503 Service Unavailable") is returned.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/pools/{{pool_name}}/node-config-template`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_name
    required    string    path    **Definition**: Pool name.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ShowPoolNodeConfigTemplate --cli-profile=profileName --project_id=value --pool_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**: API version.
    **Range**: The value is fixed to **v2**.
  kind
    string    **Definition**: Configuration type.
    **Range**: The value is fixed to **NodeConfigTemplate**.
  metadata.name
    string    **Definition**: Node name.
    **Range**: The value is fixed to **node-config-template**.
  spec.templates.[N].configs
    object    **Definition**: Supported configuration items and default values.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiversion": "v2",
  "kind": "NodeConfigTemplate",
  "metadata": {
    "name": "node-config-template"
  },
  "spec": {
    "templates": [
      {
        "configs": {
          "cpu_manager": {
            "mode": "none"
          },
          "drop_cache": {
            "mode": "disable"
          },
          "transparent_hugepage": {
            "mode": "never"
          }
        }
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
