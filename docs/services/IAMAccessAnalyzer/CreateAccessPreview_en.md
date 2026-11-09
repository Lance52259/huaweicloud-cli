# CreateAccessPreview

Create preview access.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `POST /v5/analyzers/{{analyzer_id}}/access-previews`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAMAccessAnalyzer CreateAccessPreview --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAMAccessAnalyzer CreateAccessPreview --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "configurations": {
      "iam_agency": {
        "trust_policy": "string"
      },
      "kms_cmk": {
        "grants": "string"
      },
      "obs_bucket": {
        "bucket_acl": "string",
        "bucket_policy": "string"
      }
    },
    "resource_urn": "string"
  },
  "path": {
    "analyzer_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAMAccessAnalyzer CreateAccessPreview --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  access_preview_id
    string    Unique identifier of an access preview
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "access_preview_id": "{access_preview_id}"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
