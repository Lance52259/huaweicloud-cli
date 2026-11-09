# CreateFunctionApp

This API is used to create an application.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fgs/applications`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agency_name
    optional    string    body    Agency name.
  --description
    optional    string    body    Description of the application.
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
  --name
    optional    string    body    Application name.
  --params.{*}
    optional    string    body    Template parameters.
  --template_id
    optional    string    body    ID of the template used by the application.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph CreateFunctionApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph CreateFunctionApp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_name": "string",
    "description": "string",
    "enterprise_project_id": "string",
    "name": "string",
    "params": {
      "{*}": "value"
    },
    "template_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph CreateFunctionApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  application_id
    string    Application ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application_id": "cca14689-2a40-425a-86f8-14556a0fff9c"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
