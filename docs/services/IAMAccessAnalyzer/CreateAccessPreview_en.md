# CreateAccessPreview

Create preview access.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `POST /v5/analyzers/{{analyzer_id}}/access-previews`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
  --resource_urn
    required    string    body    Unique identifier of a resource
  --configurations.iam_agency.trust_policy
    optional    string    body    JSON policy document
  --configurations.kms_cmk.grants
    optional    string    body    Used to authorize encryption keys
  --configurations.obs_bucket.bucket_acl
    optional    string    body    String format of the bucket ACL XML file
  --configurations.obs_bucket.bucket_policy
    optional    string    body    JSON policy document
```

## Examples

1. Run `hcloud IAMAccessAnalyzer CreateAccessPreview --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAMAccessAnalyzer CreateAccessPreview --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "configurations": {
      "iam_agency": {
        "trust_policy": "value"
      },
      "kms_cmk": {
        "grants": "value"
      },
      "obs_bucket": {
        "bucket_acl": "value",
        "bucket_policy": "value"
      }
    },
    "resource_urn": "value"
  },
  "path": {
    "analyzer_id": "value"
  }
}
```

```bash
hcloud IAMAccessAnalyzer CreateAccessPreview --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "access_preview_id": "{access_preview_id}"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
