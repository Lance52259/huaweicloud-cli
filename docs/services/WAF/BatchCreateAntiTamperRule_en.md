# BatchCreateAntiTamperRule

This API is used to add a web tamper protection rule to multiple policies at once.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/rule/antitamper`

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
    optional    array<string>    query    **Definition**
    Protection policy ID list. You can call the **ListPolicy** API to obtain the policy IDs.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --hostname
    required    string    body    Protected websites. You can query the list of websites protected with cloud-mode WAF by calling the **ListHost API**. The value of the **hostname** field in the response body is the protected website list.
  --policy_ids.[N]
    required    array<string>    body    IDs of policies to which rules are added. Obtain the policy ID by calling the **ListPolicy** API. Policies are separated by commas (,).
  --url
    required    string    body    URL protected by the web tamper protection rule. The value must be in the standard URL format, for example, /admin/xxx or /admin/\*. The characters \* in the end indicate the path prefix.
  --description
    optional    string    body    Rule description.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF BatchCreateAntiTamperRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF BatchCreateAntiTamperRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "hostname": "string",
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
    "policyids": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF BatchCreateAntiTamperRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Rule ID
  policyid
    string    Policy ID
  hostname
    string    Domain name protected by the web tamper protection rule
  url
    string    URL for the web tamper protection rule
  description
    string    Timestamp the rule was created.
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "SDK test.",
  "hostname": "www.test.com",
  "id": "id",
  "policyid": "policy_id",
  "url": "/test"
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
