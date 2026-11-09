# CreateEnvironment

Creating an Environment in an Application.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `POST /v1/applications/{{application_id}}/environments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --application_id
    required    string    path    Application ID
  --deploy_type
    required    integer    body    Specifies the deployment type. The value can be 0 (host) or 1 (kubernetes).
  --name
    required    string    body    Environment name
  --os
    required    string    body    Operating system: windows|linux, which must be the same as that of the host cluster
  --project_id
    required    string    body    Project ID
  --description
    optional    string    body    Environment description
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy CreateEnvironment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy CreateEnvironment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "deploy_type": 0,
    "description": "Environment description",
    "name": "string",
    "os": "linux",
    "project_id": "string"
  },
  "path": {
    "application_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy CreateEnvironment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  id
    string    Environment ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "140ca97e701d4c4c93c5932d5bdb32ec",
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
