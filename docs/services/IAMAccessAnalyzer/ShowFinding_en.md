# ShowFinding

Retrieve information about the specified finding.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `GET /v5/analyzers/{{analyzer_id}}/findings/{{finding_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
  --finding_id
    required    string    path    Unique identifier of a finding
```

## Examples

```bash
hcloud IAMAccessAnalyzer ShowFinding --cli-profile=profileName --analyzer_id=value --finding_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "finding": {
    "action": [
      "obs:bucket:listBucket"
    ],
    "analyzed_at": "2023-09-07T08:04:41.698Z",
    "condition": [
      {
        "key": "g:PrincipalOrgId",
        "value": "org_id"
      }
    ],
    "created_at": "2023-09-07T08:04:41.698Z",
    "id": "{finding_id}",
    "is_public": false,
    "principal": {
      "identifier": "{domain_id}",
      "type": "account"
    },
    "resource": "obs:{region_id}::bucket:{bucket_name}",
    "resource_owner_account": "{domain_id}",
    "resource_type": "obs:bucket",
    "sources": [
      "bucket_policy"
    ],
    "status": "active",
    "updated_at": "2023-09-07T08:04:41.698Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
