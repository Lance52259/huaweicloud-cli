# ListIgnoreRule

This API is used to query global protection whitelist (formerly false alarm masking) rules.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/policy/{{policy_id}}/ignore`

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
    10
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListIgnoreRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListIgnoreRule --skeleton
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
hcloud WAF ListIgnoreRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    The number of global protection whitelist (formerly false alarm masking) rules in the protection policy.
  items.[N].id
    string    Rule ID
  items.[N].policyid
    string    ID of the protection policy that includes the rule
  items.[N].timestamp
    integer    Timestamp the rule was created.
  items.[N].description
    string    Rule description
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
  items.[N].url
    string    The path in the false alarm masking rule. This parameter is available only when **mode** is set to **0**.
  items.[N].rule
    string    Type or ID of the rule to be masked.
  items.[N].mode
    integer    Version number.
    **0**: indicates the old version V1.
    **1**: indicates the new version V2.
    If the value of mode is **0**, the **conditions** and **multi_conditions** fields do not exist, and the **url** and **url_logic** fields exist. 
    If the value of mode is **1**, the **url** and **url_logic** fields do not exist, and either the **conditions** field or the **multi_conditions** field exists. This is determined by the actual results returned.
  items.[N].url_logic
    string    Matching logics. **equal**: A equals B; **not_equal**: A does not equal B; **contain**: A includes B; **not_contain**: A does not include B; **prefix**: the prefix includes a value; **not_prefix**: the prefix does not include a value; **suffix**: the suffix includes a value; **not_suffix**: the suffix does not include a value; **regular_match**: use a regular expression to match; **regular_not_match**: use a regular expression to exclude.
  items.[N].conditions.[N].category
    string    Field type. The value can be **ip**, **url**, **params**, **cookie**, or **header**.
  items.[N].conditions.[N].contents.[N]
    array<string>    Content. The array length must be 1. The content format varies depending on field types. For example, if the field type is ip, the value must be an IP address or IP address range. If the field type is url, the value must be a URL in standard format. If the field type is params, cookie, or header, the content format is not limited.
  items.[N].conditions.[N].logic_operation
    string    Matching logics. The matching logic varies depending on field types. If the field type is ip, equal and not_equal are supported. If the field type is **url**, **header**, **params**, or **cookie**, **equal**, **not_equal**, **contain**, **not_contain**, **prefix**, **not_prefix**, **suffix**, **not_suffix**, **regular_match**, and **regular_not_match** are supported.
  items.[N].conditions.[N].check_all_indexes_logic
    integer    If the field type is **url** or **ip**, the **check_all_indexes_logic** field does not exist. In other cases, the value **1** indicates that all subfields will be checked, the value **2** indicates that any subfield will be checked, and the value**null** indicates that custom subfields will be used.
  items.[N].conditions.[N].index
    string    If the field type is **ip** and the subfield is the client IP address, the **index** parameter does not exist. If the subfield type is **X-Forwarded-For**, the value is **x-forwarded-for**. If the field type is **params**, **header**, or **cookie**, and the subfield is user-defined, the value of **index** is the user-defined subfield.
  items.[N].domain.[N]
    array<string>    Protecting Domain Names or Protecting Websites
  items.[N].advanced.index
    string    Field type. The following field types are supported: params, cookie, header, body, and multipart.
     - If you select **params**, **cookie**, or **header**, you can select **All** or configure subfields you need.
     - If you select **body** or **multipart**, you can select **All**.
  items.[N].advanced.contents.[N]
    array<string>    Subfield of the specified field type. The default value is **all**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "conditions": [
        {
          "category": "ip",
          "contents": [
            "x.x.x.x"
          ],
          "logic_operation": "equal"
        }
      ],
      "description": "demo",
      "domain": [
        "we.test.418lab.cn"
      ],
      "id": "40484384970948d79fffe4e4ae1fc54d",
      "mode": 1,
      "policyid": "f385eceedf7c4c34a4d1def19eafbe85",
      "rule": "091004",
      "status": 1,
      "timestamp": 1650512535222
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
### Error response example (HTTP 403)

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
