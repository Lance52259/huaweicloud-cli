# UpdateSubApp

This API is used to modify a sub-application.

- Service: AOM (AOM)
- API Version: v3
- Request: `PUT /v1/sub-applications/{{sub_app_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --sub_app_id
    required    string    path    Sub-application ID.
  --name
    required    string    body    Sub-application name, which can contain 2 to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  --description
    optional    string    body    Description, which can contain up to 255 characters.
  --display_name
    optional    string    body    Display name of a sub-application, which can contain 2 to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM UpdateSubApp/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM UpdateSubApp/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "display_name": "string",
    "name": "string"
  },
  "path": {
    "sub_app_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM UpdateSubApp/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
