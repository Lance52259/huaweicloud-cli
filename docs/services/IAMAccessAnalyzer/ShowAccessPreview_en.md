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
