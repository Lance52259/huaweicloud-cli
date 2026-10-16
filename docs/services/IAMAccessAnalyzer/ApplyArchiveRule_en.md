# ApplyArchiveRule

Apply archive rule retroactively to archive existing findings that meet the archive rule criteria.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `POST /v5/analyzers/{{analyzer_id}}/archive-rules/{{archive_rule_id}}/apply`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
  --archive_rule_id
    required    string    path    Unique identifier of an archive rule
```

## Examples

```bash
hcloud IAMAccessAnalyzer ApplyArchiveRule --cli-profile=profileName --analyzer_id=value --archive_rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
