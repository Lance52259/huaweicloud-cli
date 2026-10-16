# ListAuditRuleScopes

Querying the Policy List of an Audit Scope

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/{{instance_id}}/dbss/audit/rule/scopes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    **Constraints**
    N/A
    **Range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    **Default Value**:
    N/A
  --limit
    optional    string    query    **Definition**:
    Number of records queried on each page.
    **Constraints**
    Only integers greater than 0 are supported.
    **Range**:
    Greater than 0 and less than or equal to 10000
    **Default Value**:
    The default value is 100.
  --offset
    optional    string    query    **Definition**:
    Pagination offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**
    Only integers greater than or equal to 0 are supported.
    **Range**:
    Greater than or equal to 0
    **Default Value**:
    The default value is 0.
```

## Examples

```bash
hcloud DBSS ListAuditRuleScopes --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  scopes.[N].id
    string    Audit scope rule ID
  scopes.[N].name
    string    Audit scope name
  scopes.[N].action
    string    Actions in the audit scope
  scopes.[N].status
    string    Audit scope rule status. The options are as follows:
    - OFF: disabled
    - ON: enabled
  scopes.[N].exception_ips
    string    Exception IP address of the audit scope
  scopes.[N].source_ips
    string    Source IP address of the audit scope rule
  scopes.[N].source_ports
    string    Port of the audit scope rule
  scopes.[N].db_ids
    string    Database ID.
  scopes.[N].db_names
    string    Database name
  scopes.[N].db_users
    string    Database user.
  scopes.[N].all_audit
    boolean    Whether to perform full audit.
  total
    integer    Total number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "scopes": [
    {
      "action": "",
      "all_audit": true,
      "db_ids": "",
      "db_names": "",
      "db_users": "",
      "exception_ips": "",
      "id": "zX4W2ngBo47GiyUSBuNs",
      "name": "Full audit rules",
      "source_ips": "",
      "source_ports": "",
      "status": "ON"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
