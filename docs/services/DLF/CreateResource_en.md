# CreateResource

Creating a Resource

- Service: DLF (DLF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/resources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dependFiles.[N]
    optional    array<string>    body    -
  --desc
    optional    string    body    -
  --directory
    optional    string    body    Directory for storing the resource
  --location
    optional    string    body    OBS path of the resource file
  --name
    optional    string    body    -
  --type
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLF CreateResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLF CreateResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dependFiles": [
      {}
    ],
    "desc": "string",
    "directory": "string",
    "location": "string",
    "name": "string",
    "type": "archive"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLF CreateResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
