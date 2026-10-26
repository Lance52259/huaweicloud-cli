# UpdateBotMRuleDefenseStrategy

Update BotM behavior detection rule protection policy

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/bot-manager/rule/defense-strategy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    policyId
  --high.defense_action
    optional    integer    body    **Definition**
    ID of the protective action corresponding to the protection level. **101**: block; **102**: allow.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --high.threshold
    optional    integer    body    **Definition**
    Score threshold corresponding to the protection level. If the score reaches the threshold, the risk score threshold of the current protection level is triggered.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --low.defense_action
    optional    integer    body    **Definition**
    ID of the protective action corresponding to the protection level. **101**: block; **102**: allow.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --low.threshold
    optional    integer    body    **Definition**
    Score threshold corresponding to the protection level. If the score reaches the threshold, the risk score threshold of the current protection level is triggered.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --medium.defense_action
    optional    integer    body    **Definition**
    ID of the protective action corresponding to the protection level. **101**: block; **102**: allow.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --medium.threshold
    optional    integer    body    **Definition**
    Score threshold corresponding to the protection level. If the score reaches the threshold, the risk score threshold of the current protection level is triggered.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdateBotMRuleDefenseStrategy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateBotMRuleDefenseStrategy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "high": {
      "defense_action": 1,
      "threshold": 1
    },
    "low": {
      "defense_action": 1,
      "threshold": 1
    },
    "medium": {
      "defense_action": 1,
      "threshold": 1
    }
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF UpdateBotMRuleDefenseStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    boolean    **Definition**
    Result.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": true
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
