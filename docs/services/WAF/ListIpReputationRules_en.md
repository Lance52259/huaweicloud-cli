# ListIpReputationRules

This API is used to query the threat intelligence rule list.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/policy/{{policy_id}}/ip-reputation`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Definition**
    Policy ID. You can call the **ListPolicy API** to obtain the policy ID.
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

Run `hcloud WAF ListIpReputationRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListIpReputationRules --skeleton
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
hcloud WAF ListIpReputationRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**
    Number of rules in the policy
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].name
    string    **Definition**
    Rule name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].id
    string    **Definition**
    Rule ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].policyid
    string    **Definition**
    Policy ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].type
    string    **Definition**
    IP reputation library type.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].description
    string    **Definition**
    Rule description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].tags.[N]
    array<string>    **Definition**
    Reputation IDC
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].status
    integer    **Definition**
    Rule status. **0**: disabled. **1**: enabled.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].action.category
    string    **Definition**
    Action type:
     - **pass**: WAF allows requests.
     - **block**: WAF blocks detected attacks.
     - **log**: WAF only logs detected attacks.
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
  "items": [
    {
      "action": {
        "category": "block"
      },
      "description": "Intelligence matching rules based on IDC source IP addresses to block access from high-risk IP addresses.",
      "id": "rule-8f76543210abcdefg",
      "name": "IDC IP intelligence rule - CN North4",
      "policyid": "policy-1234567890fedcba",
      "status": 1,
      "tags": [
        "AliCloud",
        "TencentCloud"
      ],
      "type": "idc"
    },
    {
      "action": {
        "category": "log"
      },
      "description": "IP reputation rule for blocking access from high-risk IP addresses outside China.",
      "id": "rule-0987654321fedcba",
      "name": "IP reputation rule - CN East-Shanghai2",
      "policyid": "policy-876543210abcdefg",
      "status": 0,
      "tags": [
        "AWS",
        "GoogleCloud"
      ],
      "type": "overseas"
    }
  ],
  "total": 2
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
