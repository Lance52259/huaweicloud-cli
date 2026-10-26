# ShowObsBucketAcl

query OBS bucket ACL

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/obs/bucket/acl`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --bucket_name
    required    string    query    OBS bucket name
```

## Examples

```bash
hcloud DAS ShowObsBucketAcl --cli-profile=profileName --project_id=value --instance_id=value --bucket_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  bucket_risk
    string    bucket risk
  message
    string    information
  obs_acl
    string    bucket ACL
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
