# UpdateFile

This API is used to upgrade repository file contents.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/git/files/{{namespace}}/{{project}}/{{path}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Repo-Auth
    required    string    header    Authorization name.
  --namespace
    required    string    path    Namespace ID or URL code name.
  --path
    required    string    path    File path. If the value contains a slash (/), replace it with a colon (:).
  --project
    required    string    path    Repository project ID. If the value contains a slash (/), replace it with a colon (:).
  --ref
    required    string    query    Branch name, tag name, or commit SHA value.
  --content
    required    string    body    File content after Base64 encoding.
  --message
    required    string    body    Description.
  --sha
    required    string    body    Blob SHA of a file, which can be obtained through Obtaining Repository File Contents.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ServiceStage UpdateFile/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage UpdateFile/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "content": "string",
    "message": "string",
    "sha": "string"
  },
  "path": {
    "namespace": "value",
    "path": "value",
    "project": "value",
    "project_id": "value"
  },
  "query": {
    "ref": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ServiceStage UpdateFile/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  path
    string    File path.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "path": "src/test/test.yaml"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
