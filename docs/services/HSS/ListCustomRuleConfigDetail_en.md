# ListCustomRuleConfigDetail

This API is used to query details about a custom rule.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/custom/rule/config/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --rule_id
    required    string    query    **Definition**
    Rule ID.
    **Constraints**
    Mandatory.
    **Range**
    The value can contain 1 to 36 characters.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud HSS ListCustomRuleConfigDetail --cli-profile=profileName --project_id=value --rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  rule_id
    string    **Definition**
    Rule ID.
    **Range**
    The value can contain 1 to 36 characters.
  hash_type
    string    **Definition**
    Hash
    **Range**
    - **SHA-256**: sha256sum
    - **MD5**: md5sum
    - **SHA-1**: sha1sum
  auto_block
    integer    **Definition**
    Whether to automatically block alarms.
    **Range**
    - **0**: Alarms are not automatically blocked.
    - **1**: Alarms are automatically blocked.
  is_all_host
    boolean    **Definition**
    Whether to select all servers.
    **Range**
    - **true**: yes
    - **false**: no
  rule_type
    string    **Definition**
    Rule type.
    **Range**
    - **black_hash**: blacklisted hash
  rule_values.[N]
    array<string>    **Definition**
    Rule set list
    **Range**
    1 to 1000 rule values
  agent_ids.[N]
    array<string>    agentId
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agent_ids": [
    "xxx"
  ],
  "auto_block": 1,
  "hash_type": "sha256sum",
  "is_all_host": true,
  "rule_id": "1f5357ae-bbc1-453f-8397-71a860f38933",
  "rule_type": "black_hash",
  "rule_values": [
    "08a7baa28dd268f8a12bc1f6fd95869321fe51144c5bf3321a6f6305edcd5245"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
