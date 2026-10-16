# ShowIpGroup

This API is used to query IP addresses included in an address group.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/ip-group/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
```

## Examples

```bash
hcloud WAF ShowIpGroup --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  share_info.share_count
    integer    Number of users who initiate sharing.
  share_info.accept_count
    integer    Number of users who accept the sharing.
  share_info.process_status
    integer    Handling status.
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
    "1.1.1.1": "demo"
  },
  "ips": "1.1.1.1",
  "name": "sfddf",
  "rules": [],
  "share_info": {
    "accept_count": 0,
    "process_status": 0,
    "share_count": 0
  },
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
