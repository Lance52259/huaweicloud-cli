# DeleteArchiveRule

Delete the specified archive rule.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `DELETE /v5/analyzers/{{analyzer_id}}/archive-rules/{{archive_rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
  --archive_rule_id
    required    string    path    Unique identifier of an archive rule
```

## Examples

```bash
hcloud IAMAccessAnalyzer DeleteArchiveRule --cli-profile=profileName --analyzer_id=value --archive_rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
