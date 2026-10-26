# ListWebBasicProtectionRules

This API is used to query the built-in rules in basic web protection.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/policy/basic-protection/default-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    Language. The default value is **zh-cn**. **zh-cn**: Chinese; **en-us**: English
    **Constraints**
    N/A
    **Range**
    - **zh-cn**: Chinese
    - **en-us**: English
    **Default Value**
    zh-cn
  --application_type_names
    optional    string    query    **Definition**
    Application type, which can be obtained through the ConfirmApplicationTypes API.
    **Constraints**
    N/A
    **Range**
    For details, see the ConfirmApplicationTypes API.
    **Default Value**
    N/A
  --cve_number
    optional    string    query    **Definition**
    CVE ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --description
    optional    string    query    **Definition**
    Rule description.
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
  --from
    optional    integer    query    **Definition**
    Start time (13-digit timestamp in ms). This parameter must be used together with parameter **to**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --id
    optional    string    query    **Definition**
    Rule ID. A rule ID uniquely identifies a rule.
    **Constraints**
    N/A
    **Range**
    6 characters.
    **Default Value**
    N/A
  --level
    optional    integer    query    **Definition**
    Protection level of the rule set. If you select a loose rule set, there will be fewer false positives, but also more false negatives. If you select a tight rule set, the opposite is true.
    **Constraints**
    N/A
    **Range**
    - **1**: loose
    - **2**: medium
    - **3**: Tight
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records returned on each page of a paginated query. This parameter specifies how many records you want to retrieve each time.
    **Constraints**
    N/A
    **Range**
    [1, 1000]
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Start position for pagination query, indicating the sequence number of the record where the query starts.
    **Constraints**
    N/A
    **Range**
    [0,2147483645]
    **Default Value**
    0
  --protection_type_names
    optional    string    query    **Definition**
    Protection type.
    **Constraints**
    N/A
    **Range**
    - **vuln**: Others
    - **xss**: Cross-site scripting (XSS) attacks
    - **cmdi**: command injection attacks
    - **lfi**: local file inclusion attacks
    - **rfi**: remote file inclusion attacks
    - **webshell**: website Trojans
    - **robot**: malicious crawlers
    - **sqli**: SQL injections
    **Default Value**
    N/A
  --risk_level
    optional    integer    query    **Definition**
    Risk severity.
    **Constraints**
    N/A
    **Range**
    - **1**: high risk
    - **2**: medium risk
    - **3**: low risk
    **Default Value**
    N/A
  --to
    optional    integer    query    **Definition**
    End time (13-digit timestamp, in ms). This parameter must be used together with parameter **from**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListWebBasicProtectionRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListWebBasicProtectionRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "application_type_names": "value",
    "cve_number": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "from": 1,
    "id": "value",
    "level": 1,
    "limit": 1,
    "offset": 1,
    "protection_type_names": "value",
    "risk_level": 1,
    "to": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListWebBasicProtectionRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of built-in basic web protection rules in the policy.
  items.[N].id
    string    **Definition**
    Rule ID. Each rule has a unique ID.
    **Range**
    N/A
  items.[N].description
    string    **Definition**
    Rule description.
    **Range**
    N/A
  items.[N].cve_number
    string    **Definition**
    CVE ID.
    **Range**
    N/A
  items.[N].risk_level
    integer    **Definition**
    Risk severity.
    - **1**: high risk
    - **2**: medium risk
    - **3**: low risk
    **Range**
    - 1
    - 2
    - 3
  items.[N].application_type
    string    **Definition**
    Application type.
    **Range**
    N/A
  items.[N].protection_type
    string    **Definition**
    Protection type.
    **Range**
    N/A
  items.[N].effective_time
    integer    **Definition**
    Effective time.
    **Range**
    N/A
  items.[N].create_time
    integer    **Definition**
    Creation time.
    **Range**
    N/A
  items.[N].update_time
    integer    **Definition**
    Update time.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "application_type": null,
      "create_time": 1618539073821,
      "cve_number": null,
      "description": "Nmap command injection attack",
      "effective_time": 0,
      "id": "122980",
      "protection_type": "cmdi",
      "risk_level": 1,
      "update_time": 1749738600000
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
