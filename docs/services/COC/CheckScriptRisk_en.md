# CheckScriptRisk

Evaluate the risks of the operation based on the operation content and return the analysis results and information. The results are for reference only.
High-risk commands affect the normal running of the system or services, or cause special files to be deleted or modified maliciously. Check whether high-risk commands are contained in the regular expression matching script.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/job/analyze-job`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Internationalization flag. zh-cn indicates Chinese, and en-us indicates English.
  --x-project-id
    optional    string    header    Project ID.
  --x-user-profile
    optional    string    header    Specifies the IAM 5.0 user information.
  --content
    required    string    body    Script Content
```

## Examples

1. Run `hcloud COC CheckScriptRisk --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CheckScriptRisk --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "content": "value"
  }
}
```

```bash
hcloud COC CheckScriptRisk --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.risk_level
    string    Risk Level
  data.blacklist_commands.[N].command_name
    string    Commands
  data.blacklist_commands.[N].command_rule
    string    Matching Rule
  data.blacklist_commands.[N].example
    string    Instances
  data.blacklist_commands.[N].description_en
    string    Blocklist Command Description
  data.blacklist_commands.[N].description_zh
    string    Description of the blocklist command in English
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "blacklist_commands": [
      {
        "command_name": "rm command",
        "command_rule": "\\s*rm\\s+.*",
        "description_en": "The rm command is included, special system files may be maliciously deleted or modified.",
        "description_zh": "If the rm command is contained, special system files may be maliciously deleted or modified.",
        "example": "rm test.txt "
      }
    ],
    "risk_level": "HIGH"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
