# ListAntitamperRule

This API is used to query the list of web tamper protection rules.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/policy/{{policy_id}}/antitamper`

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
    optional    string    query    You can obtain the ID by calling the **ListEnterpriseProject** API of EPS. To query resources associated with all enterprise projects in the current account, specify parameter **all_granted_eps**.
  --page
    optional    integer    query    Page number of the data to be returned during pagination query. The default value is **1**, indicating that the data on the first page is returned.
  --pagesize
    optional    integer    query    Number of results on each page during pagination query. Value range: **1** to **100**. The default value is **10**, indicating that each page contains 10 results.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListAntitamperRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListAntitamperRule --skeleton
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
    "page": 1,
    "pagesize": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListAntitamperRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of web tamper protection rules
  items.[N].id
    string    Rule ID
  items.[N].policyid
    string    ID of the protection policy that includes the rule
  items.[N].timestamp
    integer    Timestamp the rule was created.
  items.[N].description
    string    Rule remarks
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
  items.[N].hostname
    string    Domain name protected by the web tamper protection rule
  items.[N].url
    string    URL protected by the web tamper protection rule
  items.[N].policyname
    string    Policy Name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "description": "",
      "hostname": "www.demo.com",
      "id": "b77c3182957b46ed8f808a1998245cc4",
      "policyid": "bdba8e224cbd4d11915f244c991d1720",
      "status": 0,
      "timestamp": 1647499571037,
      "url": "/sdf"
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
