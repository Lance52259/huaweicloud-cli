# ListCustomRules

This API is used to query the list of precise protection rules.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/policy/{{policy_id}}/custom`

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
  --limit
    optional    integer    query    **Definition**
    Maximum number of records that can be returned. This parameter is used together with **offset**. If **offset** is not set, **limit** is invalid.
    **Constraints**
    N/A
    **Range**
    [1, 65535]
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset. The records after this offset will be queried. This parameter is used together with **limit**.
    **Constraints**
    N/A
    **Range**
    [0, 65535]
    **Default Value**
    N/A
  --page
    optional    integer    query    **Definition**
    Current page number. This parameter is used together with **pagesize**.
    **Constraints**
    N/A
    **Range**
    [1, RecordCount/pagesize]
    **Default Value**
    1
  --pagesize
    optional    integer    query    **Definition**
    Number of records displayed on each page. This parameter is used together with **page**.
    **Constraints**
    N/A
    **Range**
    [0, 2147483647]
    **Default Value**
    1000
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListCustomRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListCustomRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "page": 1,
    "pagesize": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListCustomRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of rules in the policy
  items.[N].id
    string    Policy ID.
  items.[N].policyid
    string    Rule ID.
  items.[N].description
    string    Rule description.
  items.[N].status
    integer    **Definition**
    Rule status, which is used to specify whether a rule is enabled or disabled.
    **Constraints**
    N/A
    **Range**
     - **0**: disabled
     - **1**: enabled
    **Default Value**
    N/A
  items.[N].conditions.[N].category
    string    Field type. The options are **url**, **user-agent**, **ip**, **params**, **cookie**, **referer**, **header**, **request_line**, **method**, and **request**.
  items.[N].conditions.[N].index
    string    Subfield 
    - If the field type is **url**, **user-agent**, **ip**, **refer**, **request_line**, **method**, or **request**, **index** is not required.
    - If the field type is **params**, **header**, or **cookie**, and the subfield is customized, the value of **index** is the customized subfield.
  items.[N].conditions.[N].logic_operation
    string    Condition matching logic.
  items.[N].conditions.[N].contents.[N]
    array<string>    Content of the conditions.
  items.[N].conditions.[N].value_list_id
    string    Reference table ID.
  items.[N].action.category
    string    Operation type.
     - **block**: WAF blocks detected attacks.
     - **pass**: WAF allows requests.
     - **log**: WAF only logs detected attacks.
  items.[N].action.followed_action_id
    string    ID of a known attack source rule. This parameter can be configured only when **category** is set to **block**.
  items.[N].action_mode
    boolean    This parameter is reserved and can be ignored.
  items.[N].priority
    integer    Priority of a rule. A small value indicates a high priority. If two rules are assigned with the same priority, the rule added earlier has higher priority. Value range: 0 to 65535.
  items.[N].timestamp
    integer    Timestamp when the precise protection rule is created.
  items.[N].time
    boolean    Time when the precise protection rule takes effect.
    - **false**: The rule takes effect immediately.
     - **true**: The rule takes effect at a customized time.
  items.[N].start
    integer    Timestamp (ms) when the precise protection rule takes effect. This parameter is returned only when time is set to true.
  items.[N].terminal
    integer    Timestamp (ms) when the precise protection rule expires. This parameter is returned only when **time** is set to **true**.
  items.[N].producer
    integer    This parameter is reserved and can be ignored.
  items.[N].name
    string    Rule name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "action": {
        "category": "block"
      },
      "action_mode": false,
      "conditions": [
        {
          "category": "url",
          "contents": [
            "test"
          ],
          "logic_operation": "contain"
        }
      ],
      "description": "",
      "id": "c637138b6fe048e4a797d1c3712e85b3",
      "name": "test",
      "policyid": "41424a44c2904e1b9e505ccdbfe8c1fb",
      "priority": 50,
      "producer": 1,
      "status": 1,
      "time": false,
      "timestamp": 1679888279852
    }
  ],
  "total": 1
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
