# UpdateSecurityPolicyControl

This API is used to update the security policy control status of instances in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/ai-agents/skills/security-policy-control`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateSecurityPolicyControl --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateSecurityPolicyControl --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateSecurityPolicyControl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
