# DownloadStepImageNew

Download Pictures

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /v4/{{project_id}}/images/{{date}}/{{file_name}}/{{file_type}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file_name
    required    string    path    File Name
  --file_type
    required    string    path    File Type
  --parent
    required    string    path    Parent Directory Name
  --sub
    required    string    path    Subdirectory Name
  --date
    required    string    path    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest DownloadStepImageNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest DownloadStepImageNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "date": "value",
    "file_name": "value",
    "file_type": "value",
    "parent": "value",
    "project_id": "value",
    "sub": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest DownloadStepImageNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
        -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"Certificate:xxxx"
```
### Error response example (HTTP 400)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "code": "string",
  "reason": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
