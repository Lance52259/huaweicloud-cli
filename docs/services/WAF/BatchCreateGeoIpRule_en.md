# BatchCreateGeoIpRule

This API is used to add a geolocation access control rule to multiple policies at once.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/rule/geoip`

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
  --geoip
    required    string    body    Geographical locations you can use for the geolocation access control rule. You can use the ShowPolicyGeoipMap API to query supported regions.
  --policy_ids.[N]
    required    array<string>    body    ID of the policy to which rules are added.
  --white
    required    integer    body    Protective action
     - **0**: WAF blocks the requests that hit the rule.
     - **1**: WAF allows the requests that hit the rule.
     - **2**: WAF only logs the requests that hit the rule.
  --description
    optional    string    body    Rule description.
  --ip_type
    optional    string    body    IP address range. If you are using dedicated WAF instances for your website, they must be upgraded to the latest version, or the service may become abnormal. Only versions later than 202412 support IP address range configuration.
    **Range**
    - v4: ipv4
    - v6: ipv6
    - any: ipv4 + ipv6
  --name
    optional    string    body    Name of a geolocation access control rule.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF BatchCreateGeoIpRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF BatchCreateGeoIpRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "geoip": "string",
    "ip_type": "v4",
    "name": "string",
    "policy_ids": [
      {}
    ],
    "white": 0
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF BatchCreateGeoIpRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Rule ID.
  name
    string    Name of the geolocation access control rule.
  policyid
    string    Policy ID.
  geoip
    string    Code of locations you can specify in geolocation access control rules.
  white
    integer    Protective action 
     - **0**: WAF blocks requests that hit the rule.
     - **1**: WAF allows requests that hit the rule.
     - **2**: WAF only records requests that hit the rule.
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
  geoTagList.[N]
    array<string>    IP Location
  ip_type
    string    IP range. v4(IPv4) /v6(IPv6) /any(IPv4 + IPv6) , default v4
  description
    string    rule description
  timestamp
    integer    Time the rule is created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "",
  "geoTagList": [
    "BJ"
  ],
  "geoip": "BJ",
  "id": "2b5788b1859547d99b01628e1a51cd1e",
  "name": "test",
  "policyid": "d9e266bd2d9a44f39194d8cc242b7846",
  "status": 1,
  "timestamp": 1782800309680,
  "white": 0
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
