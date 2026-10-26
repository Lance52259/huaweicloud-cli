# ListAntileakageRules

This API is used to query the list of information leakage prevention rules.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/policy/{{policy_id}}/antileakage`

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

Run `hcloud WAF ListAntileakageRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListAntileakageRules --skeleton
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
hcloud WAF ListAntileakageRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of information leakage prevention rules.
  items.[N].id
    string    Rule ID.
  items.[N].policyid
    string    Policy ID.
  items.[N].policyname
    string    Policy Name.
  items.[N].url
    string    URL the rule applies to.
  items.[N].category
    string    Category. **code**: response code; **sensitive**: sensitive information.
  items.[N].contents.[N]
    array<string>    Value.
  items.[N].timestamp
    integer    Timestamp the rule is created.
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
  items.[N].description
    string    Rule description.
  items.[N].action.category
    string    Operation type.
     - **block**: WAF blocks corresponding requests.
     - **log**: WAF only logs detected attacks.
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
      "category": "sensitive",
      "contents": [
        "id_card"
      ],
      "description": "demo",
      "id": "82c4f04f84fd4b2b9ba4b4ea0df8ee82",
      "policyid": "2fcbcb23ef0d48d99d24d7dcff00307d",
      "policyname": "test",
      "status": 1,
      "timestamp": 1668152426471,
      "url": "/attack"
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
