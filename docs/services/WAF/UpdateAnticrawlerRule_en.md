# UpdateAnticrawlerRule

This API is used to update a JavaScript anti-crawler rule.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/anticrawler/{{rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Definition**
    Protection policy ID. You can call the **ListPolicy** API to obtain the policy ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --rule_id
    required    string    path    **Definition**
    ID of a JavaScript anti-crawler rule. You can obtain the rule ID from the **id** field in the response body of the API for querying JavaScript anti-crawler rules (**ListAnticrawlerRules**).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    **Default Value**
    0
  --conditions.[N].category
    required    string    body    **Definition**
    Field type.
    **Constraints**
    N/A
    **Range**
     - **url**
     - **user-agent**
    **Default Value**
    N/A
  --conditions.[N].logic_operation
    required    string    body    **Definition**
    Condition matching logic.
    **Constraints**
    N/A
    **Range**
    - **contain_any**: Include any value.
    - **not_contain_all**: Exclude any value.
    - **equal_any**: Equal to any value.
    - **not_equal_all**: Not equal to any value.
    - **prefix_any**: Prefix matches any value.
    - **not_prefix_all**: Prefix does not match any of them.
    - **suffix_any**: Suffix matches any value.
    - **not_suffix_all**: Suffix does not match any of them.
    - **contain**: Contain the content.
    - **not_contain**: Do not contain the content.
    - **equal**: Equal to.
    - **not_equal**: Do not equal to.
    - **prefix**: Match the prefix.
    - **not_prefix**: Do not match the prefix.
    - **suffix**: Match the suffix.
    - **not_suffix**: Do not match the suffix.
    - **len_equal**: Length equal to.
    - **len_not_equal**: Length not equal to.
    - **len_greater**: Length greater than.
    - **len_less**: Length less than.
    - **len_greater_equal**: Length greater than or equal to.
    - **len_less_equal**: Length less than or equal to.
    - **regular_match**: Match the regular expression.
    - **regular_not_match**: Do not match the regular expression.
    **Default Value**
    N/A
  --name
    required    string    body    **Definition**
    Rule name.
    **Constraints**
    Length range: [1, 256]
    **Range**
    N/A
    **Default Value**
    N/A
  --priority
    required    integer    body    **Definition**
    Priority of a rule. A small value indicates a high priority. If two rules are assigned with the same priority, the rule added earlier has higher priority.
    **Constraints**
    N/A
    **Range**
    [0, 65535]
    **Default Value**
    N/A
  --type
    required    string    body    **Definition**
    Type of the JavaScript-based anti-crawler rule.
    **Constraints**
    The password cannot be changed.
    **Range**
     - **anticrawler_except_url**: All paths are protected except the one specified in the queried JavaScript-based anti-crawler rule.
     - **anticrawler_specific_url**: Only the path specified in queried JavaScript-based anti-crawler rule is protected.
    **Default Value**
    anticrawler_except_url
  --conditions.[N].contents.[N]
    optional    array<string>    body    **Definition**
    Content for the matching logic in the condition list.
    **Constraints**
    This parameter is mandatory when the value of **logic_operation** ends with **any** or **all**. Only one matching content is supported.
    **Range**
    The value contains 1 to 4096 characters.
    **Default Value**
    N/A
  --conditions.[N].value_list_id
    optional    string    body    **Definition**
    ID of the referenced table.
    **Constraints**
    This parameter is mandatory when the value of **logic_operation** ends with **any** or **all**. The type of the referenced table must be the same as that of **category**.
    **Range**
    Obtain the referenced table ID through the ListValueList API.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdateAnticrawlerRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateAnticrawlerRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "conditions": [
      {
        "category": "url",
        "contents": [
          {}
        ],
        "logic_operation": "contain_any",
        "value_list_id": "string"
      }
    ],
    "name": "string",
    "priority": 0,
    "type": "anticrawler_except_url"
  },
  "path": {
    "policy_id": "value",
    "project_id": "value",
    "rule_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF UpdateAnticrawlerRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Rule ID.
  policyid
    string    Policy ID.
  conditions.[N].category
    string    **Definition**
    Field type.
    **Constraints**
    N/A
    **Range**
     - **url**
     - **user-agent**
    **Default Value**
    N/A
  conditions.[N].logic_operation
    string    **Definition**
    Condition matching logic.
    **Constraints**
    N/A
    **Range**
    - **contain_any**: Include any value.
    - **not_contain_all**: Exclude any value.
    - **equal_any**: Equal to any value.
    - **not_equal_all**: Not equal to any value.
    - **prefix_any**: Prefix matches any value.
    - **not_prefix_all**: Prefix does not match any of them.
    - **suffix_any**: Suffix matches any value.
    - **not_suffix_all**: Suffix does not match any of them.
    - **contain**: Contain the content.
    - **not_contain**: Do not contain the content.
    - **equal**: Equal to.
    - **not_equal**: Do not equal to.
    - **prefix**: Match the prefix.
    - **not_prefix**: Do not match the prefix.
    - **suffix**: Match the suffix.
    - **not_suffix**: Do not match the suffix.
    - **len_equal**: Length equal to.
    - **len_not_equal**: Length not equal to.
    - **len_greater**: Length greater than.
    - **len_less**: Length less than.
    - **len_greater_equal**: Length greater than or equal to.
    - **len_less_equal**: Length less than or equal to.
    - **regular_match**: Match the regular expression.
    - **regular_not_match**: Do not match the regular expression.
    **Default Value**
    N/A
  conditions.[N].contents.[N]
    array<string>    **Definition**
    Content for the matching logic in the condition list.
    **Constraints**
    This parameter is mandatory when the value of **logic_operation** ends with **any** or **all**. Only one matching content is supported.
    **Range**
    The value contains 1 to 4096 characters.
    **Default Value**
    N/A
  conditions.[N].value_list_id
    string    **Definition**
    ID of the referenced table.
    **Constraints**
    This parameter is mandatory when the value of **logic_operation** ends with **any** or **all**. The type of the referenced table must be the same as that of **category**.
    **Range**
    Obtain the referenced table ID through the ListValueList API.
    **Default Value**
    N/A
  name
    string    Rule name.
  type
    string    **Definition**
    Type of the JavaScript-based anti-crawler rule.
    **Constraints**
    N/A
    **Range**
     - **anticrawler_except_url**: All paths are protected except the one specified in the queried JavaScript-based anti-crawler rule.
     - **anticrawler_specific_url**: Only the path specified in queried JavaScript-based anti-crawler rule is protected.
    **Default Value**
    anticrawler_except_url
  timestamp
    integer    Timestamp the rule is created.
  status
    integer    **Definition**
    Rule status, which is used to specify whether a rule is enabled or disabled.
    **Constraints**
    N/A
    **Range**
     - **0**: disabled
     - **1**: enabled
    **Default Value**
    N/A
  priority
    integer    Priority of a rule. A small value indicates a high priority. If two rules are assigned with the same priority, the rule added earlier has higher priority. Value range: 0 to 65,535
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "conditions": [
    {
      "category": "url",
      "contents": [
        "/test66"
      ],
      "logic_operation": "contain"
    }
  ],
  "id": "7e7983bf2c9c41029d642bcbf819346d",
  "name": "test66",
  "policyid": "0681f69f94ac408e9688373e45a61fdb",
  "priority": 50,
  "status": 1,
  "timestamp": 1678931492172,
  "type": "anticrawler_except_url"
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
