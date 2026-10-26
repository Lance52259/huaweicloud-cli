# ListPolicyProtectRules

This API is used to query protection rules of a specified type in all policies.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/policy/{{rule_type}}/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --rule_type
    required    string    path    **Definition**
    Type of the rule to be queried.
    **Constraints**
    N/A
    **Range**
    - **cc**: CC attack protection
    - **custom**: precise protection rules
    - **whiteblackip**: blacklist and whitelist
    - **geoip**: geolocation-based protection
    - **ip-reputation**: threat intelligence
    - **antitamper**: anti-tamper events
    - **antileakage**: sensitive information leakage prevention
    - **ignore**: global protection whitelist (formerly false alarm masking)
    - **privacy**: privacy masking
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
  --page
    optional    integer    query    **Definition**
    Page number of the data to be returned in a query.
    **Constraints**
    N/A
    **Range**
    The valid range of **page** depends on the total data volume and the value of **pagesize**. The value cannot be greater than the total number of pages.
    **Default Value**
    1
  --pagesize
    optional    integer    query    **Definition**
    Number of results per page in a query.
    **Constraints**
    N/A
    **Range**
    [0, Total data volume]
    **Default Value**
    1000
  --policyids
    optional    string    query    **Definition**
    Policy ID list. Obtain the policy ID by calling the **ListPolicy** API. Policies are separated by commas (,).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListPolicyProtectRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListPolicyProtectRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "rule_type": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "page": 1,
    "pagesize": 1,
    "policyids": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListPolicyProtectRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of policies.
  items.[N]
    array<object>    testetsttttt
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "action": {
        "category": "captcha"
      },
      "aging_time": 0,
      "conditions": [
        {
          "category": "url",
          "contents": [
            "/url"
          ],
          "logic_operation": "contain"
        }
      ],
      "description": "",
      "domain_aggregation": false,
      "id": "f88c5eabff9b4ff9ba6e7dd8e38128ba",
      "limit_num": 10,
      "limit_period": 60,
      "lock_time": 0,
      "mode": 1,
      "name": "test",
      "policyid": "d471eef691684f1c8d7784532fd8f4bd",
      "producer": 1,
      "region_aggregation": false,
      "status": 1,
      "tag_type": "ip",
      "timestamp": 1678873040603,
      "total_num": 0,
      "unaggregation": false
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
