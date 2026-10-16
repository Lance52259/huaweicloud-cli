# AddBuckets

This API is used to add a data asset scanning authorization.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sdg/asset/obs/buckets`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    optional    string    query    Asset type
  --buckets.[N].asset_name
    optional    string    body    asset_name
  --buckets.[N].bucket_name
    optional    string    body    bucket_name
  --buckets.[N].bucket_policy
    optional    string    body    bucket_policy
  --buckets.[N].location
    optional    string    body    location
```

## Examples

1. Run `hcloud DSC AddBuckets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC AddBuckets --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "buckets": [
      {
        "asset_name": "value",
        "bucket_name": "value",
        "bucket_policy": "value",
        "location": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "type": "value"
  }
}
```

```bash
hcloud DSC AddBuckets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  msg
    string    Returned message
  status
    string    Return status, for example, '200', '400'.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "msg": "xxxx",
  "status": "RESPONSE_SUCCESS"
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
