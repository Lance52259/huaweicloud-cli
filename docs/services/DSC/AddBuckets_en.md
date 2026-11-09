# AddBuckets

This API is used to add a data asset scanning authorization.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sdg/asset/obs/buckets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DSC AddBuckets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC AddBuckets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "buckets": [
      {
        "asset_name": "string",
        "bucket_name": "string",
        "bucket_policy": "string",
        "location": "string"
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DSC AddBuckets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
