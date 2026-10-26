# UpdateBotMTrafficDetectionCondition

Update BotM traffic detection condition

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/bot-manager/traffic-detection-condition/{{condition_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --condition_id
    required    string    path    Traffic detection condition ID
  --policy_id
    required    string    path    policyId
  --condition.id
    optional    string    body    **Definition**
    ID, which uniquely identifies a traffic detection condition.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --condition.logical_operator
    optional    string    body    **Definition**
    Logical operator, which indicates the logical relationship of the matching condition (for example, **contain** indicates the condition must be included.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --condition.match_contents.[N]
    optional    array<string>    body    **Definition**
    Match content, which is the list of specific values (for example, specific URL paths) that meet the filtering conditions.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --condition.match_field
    optional    string    body    **Definition**
    Match field (category), which identifies the type of the field for filtering traffic. For example, **url** indicates the URL path.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --condition.match_field_index
    optional    string    body    **Definition**
    Subfield, which is the refined dimension of the match field. If no subfield is available, leave this parameter empty.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --condition.value_list_res
    optional    string    body    **Definition**
    Reference table ID, which is the ID of the preset match content list. If no match content list is available, leave this parameter empty.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdateBotMTrafficDetectionCondition --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateBotMTrafficDetectionCondition --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "condition": {
      "id": "value",
      "logical_operator": "value",
      "match_contents": [
        {}
      ],
      "match_field": "value",
      "match_field_index": "value",
      "value_list_res": "value"
    }
  },
  "path": {
    "condition_id": "value",
    "policy_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF UpdateBotMTrafficDetectionCondition --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    ID, which uniquely identifies a traffic detection condition.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  match_field
    string    **Definition**
    Match field (category), which identifies the type of the field for filtering traffic. For example, **url** indicates the URL path.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  match_field_index
    string    **Definition**
    Subfield, which is the refined dimension of the match field. If no subfield is available, leave this parameter empty.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  logical_operator
    string    **Definition**
    Logical operator, which indicates the logical relationship of the matching condition (for example, **contain** indicates the condition must be included.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  match_contents.[N]
    array<string>    **Definition**
    Match content, which is the list of specific values (for example, specific URL paths) that meet the filtering conditions.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  value_list_res
    string    **Definition**
    Reference table ID, which is the ID of the preset match content list. If no match content list is available, leave this parameter empty.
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
  "id": "",
  "logical_operator": "contain",
  "match_contents": [
    "aa"
  ],
  "match_field": "url",
  "match_field_index": "string",
  "value_list_res": "55454"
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
