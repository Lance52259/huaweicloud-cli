# CreateFactoryEnv

Create environment variables

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/factory/env`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    optional    string    header    Workspace ID
  --params.[N].desc
    optional    string    body    Description Information
  --params.[N].name
    optional    string    body    Environment Variable Name
  --params.[N].type
    optional    string    body    Environment Variable Type
  --params.[N].value
    optional    string    body    Environment Variable Value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateFactoryEnv --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateFactoryEnv --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "params": [
      {
        "desc": "value",
        "name": "value",
        "type": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio CreateFactoryEnv --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Values are true or false
  status_code
    integer    200 indicates successful return
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "status_code": 200
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
