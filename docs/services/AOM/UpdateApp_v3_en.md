# UpdateApp

This API is used to modify an application.

- Service: AOM (AOM)
- API Version: v3
- Request: `PUT /v1/applications/{{application_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --application_id
    required    string    path    Application ID.
  --name
    required    string    body    Name, which can contain 2 to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  --description
    optional    string    body    Description which can contain up to 255 characters.
  --display_name
    optional    string    body    Display name, which can contain 2 to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  --eps_id
    optional    string    body    ID of the enterprise project associated with the application. This parameter is mandatory for enterprise users.
  --register_type
    optional    string    body    During frontend invocation, the default value is **CONSOLE** and no parameter needs to be transferred. During REST API invocation, the default value is **API**. You can change the value to **SERVICE_DISCOVERY** when necessary. This parameter is mandatory during application creation and optional during application modification.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM UpdateApp/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM UpdateApp/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "display_name": "string",
    "eps_id": "string",
    "name": "string",
    "register_type": "API"
  },
  "path": {
    "application_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM UpdateApp/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
