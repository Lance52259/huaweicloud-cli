# ResetSupabaseApplicationApiKey

Asynchronously reset ApiKey. After the agent async action succeeds, the old Key is set to deleted and the new Key is set to normal, switched atomically in the same transaction.
The new Key does not reuse the old Key ID. Returns job_id, requires polling list_job_info.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/ai-application/{{application_id}}/supabase/api-key/{{key_id}}/reset`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    -
  --application_id
    required    string    path    -
  --key_id
    required    string    path    -
```

## Examples

```bash
hcloud RDS ResetSupabaseApplicationApiKey --cli-profile=profileName --project_id=value --application_id=value --key_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    -
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
