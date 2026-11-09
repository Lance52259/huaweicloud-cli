# CreateDockerRepositories

Create a Docker repository

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `POST /cloudartifact/v5/repositories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --display_name
    required    string    body    Repository display name
  --format
    required    string    body    Repository format
  --type
    required    string    body    Repository type
  --description
    optional    string    body    Repository description
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact CreateDockerRepositories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact CreateDockerRepositories --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "display_name": "string",
    "format": "string",
    "type": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact CreateDockerRepositories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Result status
  trace_id
    string    Request id
  result
    object    Returned result of the request. The return value varies according to the API
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "delete file success!",
  "status": "success",
  "trace_id": "143006-1700618253925-55"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "status": "string",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
