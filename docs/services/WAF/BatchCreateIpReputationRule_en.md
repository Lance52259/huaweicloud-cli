# BatchCreateIpReputationRule

This API is used to add a threat intelligence access control rule to multiple policies at once.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/rule/ip-reputation`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --policyids
    optional    string    query    **Definition**
    Policy ID list. Obtain the policy ID by calling the **ListPolicy** API. Policies are separated by commas (,).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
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
  --policy_ids.[N]
    required    array<string>    body    **Definition**
    IDs of policies to which rules are added. Obtain the policy ID by calling the **ListPolicy** API. Policies are separated by commas (,).
    **Constraints**
    Cannot be empty.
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

Run `hcloud WAF BatchCreateIpReputationRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF BatchCreateIpReputationRule --skeleton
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
    "policy_ids": [
      {}
    ],
    "tags": [
      {}
    ],
    "type": "idc"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "policyids": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF BatchCreateIpReputationRule --cli-profile=profileName --cli-jsonInput=request.json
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
    Rule creation timestamp (in ms).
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
    Tag list, which is the associated intelligence IDs.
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"id\": \"1bda762a76704445a35d9e1f3eaeec74\",\n  \"policyid\": \"9d7f27e4073640618ee20947471f1a25\",\n  \"name\": \"dddd\",\n  \"type\": \"idc\",\n  \"status: 1,\n  \"timestamp\": 1782803324297,\n  \"tags\": [\n    \"HW\",\n    \"Google\"\n  ],\n  \"action\": {\n    \"category\": \"block\"\n  },\n  \"policyname\":\"demo\",\n  \"description\":\"a\"\n}"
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
