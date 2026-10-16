# UpdateConfiguration

This API is used to modify a specified parameter template.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/configurations/{{config_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --config_id
    required    string    path    Parameter template ID
  --description
    optional    string    body    Parameter template description. It contains a maximum of 256 characters except the following special characters: >!<"&'= Its value is left blank by default.
  --name
    optional    string    body    Parameter template name. It contains a maximum of 64 characters and can contain only uppercase letters, lowercase letters, digits, hyphens (-), underscores (_), and periods (.).
  --values.{*}
    optional    string    body    Parameter values defined by users based on the default parameter templates. If this parameter is not specified, no parameter value is to be changed.
     
     - **key**: parameter name. For example, in **"max_connections":"10"**, the key is **max_connections**. If **key** is left blank, the parameter value is not to be changed. If **key** is not empty, the parameter **value** cannot be empty, either.
     - **value**: parameter value. For example, in **"max_connections":"10"**, the value is **10**.
```

## Examples

1. Run `hcloud RDS UpdateConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS UpdateConfiguration --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "values": {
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
hcloud RDS UpdateConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  configuration
    object    Parameter template information.
  configuration.id
    string    Parameter template ID.
  configuration.ignored_params
    array    All parameters that are ignored and fail to be modified in the request parameter values.
    If a parameter does not exist, the modification will fail. The names of all ignored parameters are returned by ignored_params.
  configuration.name
    string    Parameter template name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration": {
    "id": "string",
    "ignored_params": [
      "string"
    ],
    "name": "string"
  }
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
