# BatchCreateAntileakageRule

This API is used to add an information leakage prevention rule to multiple policies at once.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/rule/antileakage`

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
    IDs of policies to which rules are added. Obtain the policy ID by calling the **ListPolicy** API. Policies are separated by commas (,).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --category
    required    string    body    Category. **code**: response code; **sensitive**: sensitive information.
  --contents.[N]
    required    array<string>    body    Rule content. HTTP status codes: 400, 401, 402, 403, 404, 405, 500, 501, 502, 503, 504, and 507; **phone**: phone number; **id_card**: ID card number; **email**: email address.
  --policy_ids.[N]
    required    array<string>    body    **Definition**
    IDs of policies to which rules are added. Obtain the policy ID by calling the **ListPolicy** API. Policies are separated by commas (,).
    **Constraints**
    Cannot be empty.
    **Range**
    N/A
    **Default Value**
    N/A
  --url
    required    string    body    URL to which the rule applies.
  --action.category
    optional    string    body    Operation type.
     - **block**: WAF blocks corresponding requests.
     - **log**: WAF only logs detected attacks.
  --description
    optional    string    body    Rule description.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF BatchCreateAntileakageRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF BatchCreateAntileakageRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": {
      "category": "block"
    },
    "category": "code",
    "contents": [
      {}
    ],
    "description": "string",
    "policy_ids": [
      {}
    ],
    "url": "string"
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
hcloud WAF BatchCreateAntileakageRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Rule ID.
  policyid
    string    Policy ID.
  url
    string    URL the rule applies to.
  category
    string    Category. **code**: response code; **sensitive**: sensitive information.
  contents.[N]
    array<string>    Content.
  timestamp
    integer    Timestamp the rule is created.
  description
    string    Description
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
  action.category
    string    Operation type.
     - **block**: WAF blocks corresponding requests.
     - **log**: WAF only logs detected attacks.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action": {
    "category": "block"
  },
  "category": "sensitive",
  "contents": [
    "id_card"
  ],
  "description": "dddd",
  "policyid": "1f973acecb6c4be9af36e18716cb0e41",
  "status": 1,
  "timestamp": 1761120154201,
  "url": "/ddd"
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
