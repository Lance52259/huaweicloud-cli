# UpdateIpGroup

This API is used to modify an IP address group.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/ip-group/{{id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**
    IP address group ID, which can be obtained by calling the API for querying the address group list (ListIpGroup).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --action
    optional    string    query    **Definition**
    This parameter is mandatory when an IP address group is modified.
    **Constraints**
    N/A
    **Range**
    - add
    - delete
    - update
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
  --ips
    required    string    body    **Definition**
    IP addresses or IP address ranges need to be separated by commas (,).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --description
    optional    string    body    Address group description.
  --ip_remarks.{*}
    optional    string    body    **Definition**
    Remarks of an IP address or IP address segment.
    **Constraints**
    The **key** must be a single IP address or IP address segment contained in the value of **ips**.
    **Range**
    The value must match the regular expression: [^<>]{0,64}
    **Default Value**
    N/A
  --name
    optional    string    body    Address group name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdateIpGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateIpGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "ip_remarks": {
      "{*}": "value"
    },
    "ips": "string",
    "name": "string"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value",
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF UpdateIpGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Address group ID.
  name
    string    Address group name.
  ips
    string    IP addresses of the address group. IP addresses or IP address ranges need to be separated by commas (,).
  ip_remarks.{*}
    string    Remarks of an IP address or IP address segment.
  size
    integer    Length of the IP address group.
  rules.[N].rule_id
    string    Rule ID.
  rules.[N].rule_name
    string    Rule name.
  rules.[N].policy_id
    string    Policy ID.
  rules.[N].policy_name
    string    Policy name.
  description
    string    Address group description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "",
  "id": "c36e896b18ee486a81026fce8e69fb1a",
  "ip_remarks": {
    "119.11.22.36": "demo"
  },
  "ips": "119.11.22.36",
  "name": "demo",
  "rules": [],
  "size": 1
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
