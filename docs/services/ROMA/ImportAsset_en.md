# ImportAsset

- This API is used to create an asset import task. The asset version and specific assets are read from the asset content.
 - A maximum of 100 applications and tasks are supported.
 - A user can create only one asset import job at a time. In other words, there should be no job in the Running state when the user creates such a job.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/assets/import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --ImportAssetRequestBody
    required    file    formData    Compressed asset file.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ImportAsset --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ImportAsset --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "ImportAssetRequestBody": "path/to/file"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ImportAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of an asset import job, which can be used to query the job progress.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "ff8080814dbd65d7014dbe0d84db0013"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
