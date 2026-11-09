# DeleteAsset

This API is used to delete assets in batches.
 - You can create a task for batch deleting assets that meet specified conditions.
 - A maximum of 100 applications and tasks are supported.
 - One user can create only one asset deletion task at a time, and no task in the running state exists.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/assets/delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --apps.[N].id
    optional    string    body    Application ID.
  --tasks.[N].id
    optional    string    body    Task ID.
```

## Examples

```bash
hcloud ROMA DeleteAsset --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the asset export or deletion job, which can be used to query the job progress.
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
