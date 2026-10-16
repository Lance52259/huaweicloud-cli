# ListBuckets

This API is used to query the data asset scanning authorization.

- Service: DSC (DSC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sdg/asset/obs/buckets`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --added
    optional    boolean    query    Authorized
  --limit
    optional    integer    query    Page limit
  --offset
    optional    integer    query    Page number
```

## Examples

```bash
hcloud DSC ListBuckets --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  buckets.[N].asset_name
    string    Asset name
  buckets.[N].bucket_location
    string    Bucket location
  buckets.[N].bucket_name
    string    Bucket name
  buckets.[N].bucket_policy
    string    Bucket policy
  buckets.[N].create_time
    integer    Time created
  buckets.[N].deleted
    boolean    Deleted or not
  buckets.[N].id
    string    Bucket ID
  buckets.[N].is_deleted
    boolean    Deleted or not
  total
    integer    Total number of OBS buckets
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "buckets": [
    {
      "bucket_location": "xxxx",
      "bucket_name": "xxxx",
      "create_time": 1667379757698,
      "is_deleted": false
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
