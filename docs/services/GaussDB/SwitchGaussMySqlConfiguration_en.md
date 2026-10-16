# SwitchGaussMySqlConfiguration

This API is used to modify a parameter template for a specified DB instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/configurations/{{configuration_id}}/apply`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --configuration_id
    required    string    path    Parameter template ID.
  --instance_ids.[N]
    required    array<string>    body    Instance IDs. Up to 10 instance IDs can be returned.
  --is_update_param_group_version
    optional    boolean    body    Whether to update the version of the instance parameter group. After the update, when the instance specifications change, the default parameter specification values will be based on the latest version.
```

## Examples

1. Run `hcloud GaussDB SwitchGaussMySqlConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB SwitchGaussMySqlConfiguration --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "is_update_param_group_version": true
  },
  "path": {
    "configuration_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB SwitchGaussMySqlConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**
    
    ID of the task for applying a parameter template.
    
    **Range**
    
    N/A
  param_group_name
    string    **Definition**
    
    Parameter template name.
    
    **Range**
    
    The default **Default-TaurusDB V2.0** parameter template and custom templates are supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "bf26cf3c-d046-4080-bb45-f114be7afa5f",
  "param_group_name": "taurus_template"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
