# SwitchGaussMySqlConfiguration

This API is used to modify a parameter template for a specified DB instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/configurations/{{configuration_id}}/apply`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB SwitchGaussMySqlConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB SwitchGaussMySqlConfiguration --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB SwitchGaussMySqlConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
