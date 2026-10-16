# UpdateSecurityPolicyControl

This API is used to update the security policy control status of instances in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/skills/security-policy-control`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Language, which is used for internationalization.
    - **en-us**: English.
    - **zh-cn**: Chinese.
  --disabled_instances.[N]
    optional    array<string>    body    List of instance IDs for which security policy control needs to be disabled.
  --disabled_tags.[N]
    optional    array<string>    body    List of tags for which security policy control needs to be disabled. The format is key:value.
  --enabled_instances.[N]
    optional    array<string>    body    List of instance IDs for which security policy control needs to be enabled.
  --enabled_tags.[N]
    optional    array<string>    body    List of tags for which security policy control needs to be enabled. The format is key:value.
```

## Examples

1. Run `hcloud Workspace UpdateSecurityPolicyControl --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateSecurityPolicyControl --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "disabled_instances": [
      {}
    ],
    "disabled_tags": [
      {}
    ],
    "enabled_instances": [
      {}
    ],
    "enabled_tags": [
      {}
    ]
  }
}
```

```bash
hcloud Workspace UpdateSecurityPolicyControl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  enabled_count
    integer    Number of resources for which security policy control is enabled.
  disabled_count
    integer    Number of resources for which security policy control is disabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "disabled_count": 1,
  "enabled_count": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
