# RegisterBucket

This API is used to grant DLI the permission to access OBS buckets for saving job checkpoints and run logs.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/dli/obs-authorize`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --obs_buckets.[N]
    required    array<string>    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI RegisterBucket --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI RegisterBucket --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "obs_buckets": [
      {}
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
hcloud DLI RegisterBucket --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "message": "The following OBS buckets are authorized: bucket1"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.19005",
  "error_msg": "The request contains the names of authorized OBS buckets. Filter out the authorized OBS buckets first."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
