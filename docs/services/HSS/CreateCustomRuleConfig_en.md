# CreateCustomRuleConfig

This API is used to create a custom rule.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/custom/rule/config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS CreateCustomRuleConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateCustomRuleConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agent_ids": [
      {}
    ],
    "custom_rule_value_info": {
      "auto_block": 0,
      "hash_type": "string",
      "rule_type": "string",
      "rule_values": [
        {}
      ]
    },
    "is_all_host": true,
    "rule_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS CreateCustomRuleConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  rule_id
    string    **Definition**
    Rule ID.
    **Range**
    The value can contain 1 to 36 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rule_id": "47421976-688d-41be-b70a-6ed126231611"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
