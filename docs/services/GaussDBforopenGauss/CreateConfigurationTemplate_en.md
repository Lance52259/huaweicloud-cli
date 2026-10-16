# CreateConfigurationTemplate

This API is used to create a parameter template.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/configurations`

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
  --datastore.engine_version
    required    string    body    **Definition**:
    Engine version.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --datastore.instance_mode
    required    string    body    **Definition**:
    Instance mode.
    **Constraints**:
    N/A
    **Range**:
    basic: basic edition  enterprise: enterprise edition
    **Default Value**:
    N/A
  --name
    required    string    body    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --description
    optional    string    body    **Definition**:
    Enterprise project description.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --parameter_values.{*}
    optional    string    body    **Definition**:
    Parameter values.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud GaussDBforopenGauss CreateConfigurationTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss CreateConfigurationTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "datastore": {
      "engine_version": "value",
      "instance_mode": "value"
    },
    "description": "value",
    "name": "value",
    "parameter_values": {
      "{*}": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss CreateConfigurationTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  created_at
    string    **Definition**:
    Creation time, in UTC format. For example, 2018-05-18T06:49:06Z.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2022-08-09T03:06:52+0800",
  "id": "137eeaf0cc884ca4adffa9ebd101c115pr14",
  "name": "paramTemplate-del"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
