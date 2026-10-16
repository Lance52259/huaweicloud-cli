# UpdateCustomRuleConfig

This API is used to modify a custom rule.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/custom/rule/config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --custom_rule_value_info.auto_block
    required    integer    body    **Definition**
    Whether to automatically block alarms.
    **Constraints**
    Mandatory.
    **Range**
    - **0**: Alarms are not automatically blocked.
    - **1**: Alarms are automatically blocked.
    
    **Default Value**
    N/A
  --custom_rule_value_info.hash_type
    required    string    body    **Definition**
    Hash
    **Constraints**
    Mandatory.
    **Range**
    - **SHA-256**: sha256sum
    - **MD5**: md5sum
    - **SHA-1**: sha1sum
    
    **Default Value**
    N/A
  --custom_rule_value_info.rule_type
    required    string    body    **Definition**
    Rule type.
    **Constraints**
    Mandatory.
    **Range**
    - **black_hash**: blacklisted hash
    
    **Default Value**
    N/A
  --custom_rule_value_info.rule_values.[N]
    required    array<string>    body    **Definition**
    Rule set list
    **Constraints**
    Mandatory.
    **Range**
    1 to 1000 rule values
    **Default Value**
    N/A
  --rule_id
    required    string    body    **Definition**
    Rule ID.
    **Constraints**
    Mandatory.
    **Range**
    The value can contain 1 to 36 characters.
    **Default Value**
    N/A
  --rule_name
    required    string    body    **Definition**
    Rule name
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --agent_ids.[N]
    optional    array<string>    body    agentID
  --is_all_host
    optional    boolean    body    **Definition**
    Whether to select all servers.
    **Constraints**
    N/A
    **Range**
    - **true**: yes
    - **false**: no
    
    **Default Value**
    false
```

## Examples

1. Run `hcloud HSS UpdateCustomRuleConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS UpdateCustomRuleConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agent_ids": [
      {}
    ],
    "custom_rule_value_info": {
      "auto_block": 1,
      "hash_type": "value",
      "rule_type": "value",
      "rule_values": [
        {}
      ]
    },
    "is_all_host": true,
    "rule_id": "value",
    "rule_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud HSS UpdateCustomRuleConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
