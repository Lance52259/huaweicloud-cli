# ListArchiveRules

Retrieve a list of archive rules created for the specified analyzer.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `GET /v5/analyzers/{{analyzer_id}}/archive-rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
  --limit
    optional    integer    query    Maximum number of results on a page
  --marker
    optional    string    query    Page marker
```

## Examples

```bash
hcloud IAMAccessAnalyzer ListArchiveRules --cli-profile=profileName --analyzer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "archive_rules": [
    {
      "created_at": "2023-09-07T08:35:41.997Z",
      "filters": [
        {
          "criterion": {
            "eq": [
              "iam:agency"
            ]
          },
          "key": "resource_type"
        }
      ],
      "id": "{archive_rule_id}",
      "name": "my-archive-rules",
      "updated_at": "2023-09-07T08:35:41.997Z",
      "urn": "AccessAnalyzer:{region_id}:{domain_id}:archiveRule:{analyzer_id}/{archive_rule_id}"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
