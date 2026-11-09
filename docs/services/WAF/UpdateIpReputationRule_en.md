# UpdateIpReputationRule

This API is used to update threat intelligence access control rules.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/ip-reputation/{{rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Definition**
    Protection policy ID. You call the **ListPolicy** API and obtain the protection policy ID from the value of the **id** field in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --rule_id
    required    string    path    **Definition**
    ID of the IP intelligence access control rule. You can obtain it by calling the API for querying the threat intelligence rule list.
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
  --action.category
    required    string    body    **Definition**
    Action type
    **Constraints**
    N/A
    **Range**
     - **pass**: WAF allows requests.
     - **log**: WAF only logs detected attacks.
     - **block**: WAF blocks detected attacks.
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
  --tags.[N]
    required    array<string>    body    **Definition**
    Tag item, which is the specific intelligence identifier, for example, Google.
    **Constraints**
    N/A
    **Range**
    - Dr.Peng
    - Google
    - Tencent
    - MeiTuan
    - HW
    - Amazon
    - AliCloud
    - Microsoft
    - VNET
    **Default Value**
    N/A
  --type
    required    string    body    **Definition**
    Reputation type (currently, only IDC is supported).
    **Constraints**
    N/A
    **Range**
    - idc 
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Rule description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdateIpReputationRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateIpReputationRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": {
      "category": "log"
    },
    "description": "description",
    "name": "name",
    "tags": [
      {}
    ],
    "type": "idc"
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
hcloud WAF UpdateIpReputationRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Rule ID, which uniquely identifies a rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  policyid
    string    **Definition**
    Protection policy ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  name
    string    **Definition**
    Rule name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  type
    string    **Definition**
    Rule type, for example, **idc** indicates the data center IP intelligence type.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  tags.[N]
    array<string>    **Definition**
    Tag item, which is the specific intelligence identifier, for example, Google.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  policyname
    string    **Definition**
    Policy name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  timestamp
    integer    **Definition**
    Rule update timestamp.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  description
    string    **Definition**
    Rule description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status
    integer    **Definition**
    Rule status. **1**: enabled. **0**: disabled.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  action.category
    string    **Definition**
    Action type, for example, **log** indicates that attacks are logged only.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  isp
    string    **Definition**
    ISP.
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
  "action": {
    "category": "log"
  },
  "description": "description",
  "id": "0b53a0cd878948e7a1875909076a0f7e",
  "name": "name",
  "policyid": "6d392034d94c4e8a95a78c98127453b6",
  "status": 1,
  "tags": [
    "AliCloud",
    "Google"
  ],
  "timestamp": 1657798054082,
  "type": "idc"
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
