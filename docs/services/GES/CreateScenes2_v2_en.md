# CreateScenes2

this is a demo

- Service: GES (GES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/graphs/scenes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scenes.[N].applications.[N].algorithm_requests.[N].api
    required    string    body    action IDs supported by GES
  --scenes.[N].applications.[N].algorithm_requests.[N].command
    required    string    body    indicates the specific execution command corresponding to the API
  --scenes.[N].applications.[N].description
    required    string    body    application algorithm description
  --scenes.[N].applications.[N].name
    required    string    body    name of the application algorithm
  --scenes.[N].applications.[N].params.[N].default_value
    required    string    body    the value is empty or the default value of the parameter
  --scenes.[N].applications.[N].params.[N].name
    required    string    body    parameter name
  --scenes.[N].applications.[N].params.[N].type
    required    string    body    parameter Type
  --scenes.[N].description
    required    string    body    Scene description
  --scenes.[N].scene
    required    string    body    Scene name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GES CreateScenes2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GES CreateScenes2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "scenes": [
      {
        "applications": [
          {
            "algorithm_requests": [
              {
                "api": "string",
                "command": "string"
              }
            ],
            "description": "string",
            "name": "string",
            "params": [
              {
                "default_value": "string",
                "name": "string",
                "type": "string"
              }
            ]
          }
        ],
        "description": "string",
        "scene": "string"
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
hcloud GES CreateScenes2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    scenes result
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.7016",
  "error_msg": "this is a demo"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
