# UpdateAnalyzer

This API is used to update the configuration of an analyzer.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `PUT /v5/analyzers/{{analyzer_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
  --configuration.unused_access.unused_access_age
    optional    integer    body    Preset number of days for generating findings
  --configuration.unused_access.unused_analysis_rule.exclusions.[N].account_ids.[N]
    optional    array<string>    body    Account ID list.
  --configuration.unused_access.unused_analysis_rule.exclusions.[N].resource_tags.[N].key
    optional    string    body    Tag key
  --configuration.unused_access.unused_analysis_rule.exclusions.[N].resource_tags.[N].value
    optional    string    body    String value associated with the tag key
```

## Examples

1. Run `hcloud IAMAccessAnalyzer UpdateAnalyzer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAMAccessAnalyzer UpdateAnalyzer --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "configuration": {
      "unused_access": {
        "unused_access_age": 1,
        "unused_analysis_rule": {
          "exclusions": [
            {
              "account_ids": [
                {}
              ],
              "resource_tags": [
                {
                  "key": "value",
                  "value": "value"
                }
              ]
            }
          ]
        }
      }
    }
  },
  "path": {
    "analyzer_id": "value"
  }
}
```

```bash
hcloud IAMAccessAnalyzer UpdateAnalyzer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
