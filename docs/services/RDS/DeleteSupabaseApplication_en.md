# DeleteSupabaseApplication

Delete a Supabase application. Only the application itself is deleted; the underlying PG instance and association are retained.
Note: HTTP has no request body; delete_instance is not exposed externally and the application is always deleted only.
PG cascade deletion is reverse-triggered (PG deletion -> auto delete associated Supabase).

- Service: RDS (RDS)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/ai-application/{{application_id}}/supabase`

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
```

## Examples

```bash
hcloud RDS DeleteSupabaseApplication --cli-profile=profileName --project_id=value --application_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
