# DeleteInstance

This API is used to delete a DB instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
```

## Examples

```bash
hcloud GaussDBforNoSQL DeleteInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    The job ID for creating an instance.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "6ad4eb1f-73bd-4876-aa31-aa9a1e41c4bc"
}
```
### Error response example (HTTP default)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
