# ListIpGroup

This API is used to query IP address groups.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/ip-groups`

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
  --ip
    optional    string    query    An IP address or IP address range. If this parameter is specified, the address group that contains the IP address or IP address range is queried.
  --name
    optional    string    query    IP address group name. Fuzzy search is supported.
  --page
    optional    integer    query    Page number. The default value is **1**.
  --pagesize
    optional    integer    query    Number of records on each page. The maximum value is **100**. The default value is **10**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListIpGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListIpGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "ip": "value",
    "name": "value",
    "page": 1,
    "pagesize": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListIpGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of IP address groups in the current enterprise project. Only local address groups are listed.
  items.[N].id
    string    Address group ID.
  items.[N].name
    string    Address group name.
  items.[N].ips
    string    IP addresses of the address group. IP addresses or IP address ranges need to be separated by commas (,).
  items.[N].ip_remarks.{*}
    string    Remarks of an IP address or IP address segment.
  items.[N].size
    integer    Length of the IP address group.
  items.[N].rules.[N].rule_id
    string    Rule ID.
  items.[N].rules.[N].rule_name
    string    Rule name.
  items.[N].rules.[N].policy_id
    string    Policy ID.
  items.[N].rules.[N].policy_name
    string    Policy name.
  items.[N].share_info.share_count
    integer    Number of users who initiate sharing.
  items.[N].share_info.accept_count
    integer    Number of users who accept the sharing.
  items.[N].share_info.process_status
    integer    Handling status.
  items.[N].description
    string    Address group description.
  cloud_total
    integer    The total number of IP address groups for this user, including local and shared address groups
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cloud_total": 123,
  "items": [
    {
      "description": "",
      "id": "c36e896b18ee486a81026fce8e69fb1a",
      "ip_remarks": {
        "1.1.1.1": "demo"
      },
      "ips": "1.1.1.1",
      "name": "sfddf",
      "rules": [],
      "share_info": {
        "accept_count": 0,
        "process_status": 0,
        "share_count": 0
      }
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
