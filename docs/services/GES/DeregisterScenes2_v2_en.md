# DeregisterScenes2

This API is used to unsubscribe from a scene analysis plugin. After the subscription is canceled, you cannot use the function through application service plane APIs.

- Service: GES (GES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/graphs/{{graph_id}}/scenes/unregister`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --graph_id
    required    string    path    Graph ID
  --scenes.[N].applications.[N]
    optional    array<string>    body    List of applications you want to unsubscribe from
  --scenes.[N].name
    optional    string    body    Scene name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GES DeregisterScenes2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GES DeregisterScenes2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "scenes": [
      {
        "applications": [
          {}
        ],
        "name": "string"
      }
    ]
  },
  "path": {
    "graph_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GES DeregisterScenes2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success.[N]
    array<string>    Scene application that is successfully unsubscribed from
  failure.[N]
    array<string>    Scene application that fails to be unsubscribed from
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failure": [
    "xxx"
  ],
  "success": [
    "testCase"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.8402",
  "error_msg": "graph [demo] is not found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
