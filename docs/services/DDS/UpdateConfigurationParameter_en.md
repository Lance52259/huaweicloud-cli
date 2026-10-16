# UpdateConfigurationParameter

This API is used to modify parameters in a specified parameter template, including the parameter names, descriptions, and values.

- Service: DDS (DDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/configurations/{{config_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config_id
    required    string    path    **Definition**
    Parameter template ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --description
    optional    string    body    Parameter template description. It contains a maximum of 256 characters and does not support special characters !<>=&"' If this parameter is not transferred, the parameter template description is not changed.
  --name
    optional    string    body    The parameter template name.
    It contains a maximum of 64 characters and can contain only letters, digits, hyphens (-), underscores (_), and periods (.). If this parameter is not transferred, the parameter template name is not changed.
    The parameter template name, parameter template description, parameter name, and parameter value mapping cannot be all empty.
  --parameter_values.{*}
    optional    string    body    Mapping between parameter names and parameter values. You can customize parameter values based on the parameters in the default parameter template.
```

## Examples

1. Run `hcloud DDS UpdateConfigurationParameter --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS UpdateConfigurationParameter --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "parameter_values": {
      "{*}": "value"
    }
  },
  "path": {
    "config_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS UpdateConfigurationParameter --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
