# UpdateGaussMySqlConfiguration

This API is used to modify parameters in a specified parameter template, including the parameter names, descriptions, and values.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/configurations/{{configuration_id}}`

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
  --description
    optional    string    body    Parameter template description. This parameter is left blank by default. The description can contain a maximum of 256 characters. It cannot contain carriage returns or any of the following special characters: !<"='>&
  --name
    optional    string    body    Parameter template name.
    
    The template name can contain 1 to 64 characters. Only letters (case-sensitive), digits, hyphens (-), underscores (_), and periods (.) are allowed. The parameter template description, parameter name and mapping between parameter names and parameter values cannot be all empty.
  --parameter_values.{*}
    optional    string    body    Mapping between parameter names and parameter values. You can specify parameter values based on the parameters in the default parameter template. If this parameter is not specified, the original parameter information is retained.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UpdateGaussMySqlConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateGaussMySqlConfiguration --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "name": "string",
    "parameter_values": {
      "{*}": "value"
    }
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
hcloud GaussDB UpdateGaussMySqlConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID for modifying the parameter template.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "f6cb21fe-186a-4931-b20d-764ced1f1f6b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
