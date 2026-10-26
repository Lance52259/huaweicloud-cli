# ShowAnalyzer

Retrieve information about the specified analyzer.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `GET /v5/analyzers/{{analyzer_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
```

## Examples

```bash
hcloud IAMAccessAnalyzer ShowAnalyzer --cli-profile=profileName --analyzer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "analyzer": {
    "created_at": "2023-09-07T07:51:10.502Z",
    "id": "{analyzer_id}",
    "last_analyzed_resource": "iam::{domain_id}:agency:{agency_name}",
    "last_resource_analyzed_at": "2023-09-07T07:51:10.502Z",
    "name": "my-analyzer",
    "status": "active",
    "tags": [
      {
        "key": "key-1",
        "value": "value-1"
      }
    ],
    "type": "account",
    "urn": "AccessAnalyzer:{region_id}:{domain_id}:analyzer:{analyzer_id}"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
