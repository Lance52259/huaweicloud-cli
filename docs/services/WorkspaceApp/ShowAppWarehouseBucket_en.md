# ShowAppWarehouseBucket

Queries user application repository buckets.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-warehouse/bucket`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud WorkspaceApp ShowAppWarehouseBucket --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Unique ID.
  bucket_name
    string    Bucket name
  is_user_create_bucket
    boolean    Whether the bucket is created by the user.
  update_time
    string    Time when the bucket record is updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bucket_name": "my-bucket-name",
  "id": "439d64d37c8b495f97bc0d1662a36485",
  "is_user_create_bucket": true,
  "update_time": "2016-03-28T00:00:00Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
