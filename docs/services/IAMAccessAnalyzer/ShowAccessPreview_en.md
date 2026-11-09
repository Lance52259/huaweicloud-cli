# ShowAccessPreview

Retrieve information about the specified preview access.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `GET /v5/analyzers/{{analyzer_id}}/access-previews/{{access_preview_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --access_preview_id
    required    string    path    Unique identifier of an access preview
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
```

## Examples

```bash
hcloud IAMAccessAnalyzer ShowAccessPreview --cli-profile=profileName --access_preview_id=value --analyzer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  access_preview.access_preview_id
    string    Unique identifier of an access preview
  access_preview.analyzer_id
    string    Unique identifier of an analyzer
  access_preview.configurations.iam_agency.trust_policy
    string    JSON policy document
  access_preview.configurations.obs_bucket.bucket_acl
    string    String format of the bucket ACL XML file
  access_preview.configurations.obs_bucket.bucket_policy
    string    JSON policy document
  access_preview.configurations.kms_cmk.grants
    string    Used to authorize encryption keys
  access_preview.created_at
    string    Time when the access preview is created
  access_preview.status
    string    Status of an access preview.
    - **creating**: The preview is being created.
    - **completed**: The preview is created.
    - **failed**: Failed to create the preview.
  access_preview.status_reason.code
    string    Reason for the status of an access preview
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_preview": {
    "access_preview_id": "{access_preview_id}",
    "analyzer_id": "{analyzer_id}",
    "configurations": {
      "iam_agency": {
        "trust_policy": "{\"Version\":\"5.0\",\"Statement\":[{\"Condition\":{\"StringMatch\":{\"g:PrincipalOrgId\":[\"org_id\"]}},\"Action\":[\"sts:agencies:assume\",\"sts::tagSession\",\"sts::setSourceIdentity\"],\"Effect\":\"Allow\",\"Principal\":{\"IAM\":[\"dd...\"]}}]}"
      }
    },
    "created_at": "2023-09-07T07:26:23.440Z",
    "status": "completed"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
