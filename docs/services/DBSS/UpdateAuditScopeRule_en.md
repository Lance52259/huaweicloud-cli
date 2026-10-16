# UpdateAuditScopeRule

Edit Audit Scope Rule

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v3/{{project_id}}/audit/{{instance_id}}/rule/scopes/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**:
    Audit scope ID. You can obtain the value from the ID field of the API for querying the audit scope policy list.
    ** Restrictions**:
    N/A
    **Range**:
    The value is subject to the value of the API for querying the audit scope policy list. The value is a string of 16 to 64 characters.
    ** Default value**:
    N/A
  --instance_id
    required    string    path    **Definition**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    ** Restrictions**:
    N/A
    **Range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    ** Default value**:
    N/A
  --db_ids
    required    string    body    Database ID. Use commas (,) to separate multiple IDs. To specify all values, set it to [ALL].
  --db_names
    required    string    body    Database name. Use commas (,) to separate multiple database names. To specify all values, set it to [All databases].
  --rule_name
    required    string    body    Name
  --action
    optional    string    body    Operation type. Use commas (,) to separate multiple operation types.
  --db_users
    optional    string    body    Database account. Use commas (,) to separate multiple accounts.
  --exception_ips
    optional    string    body    Exception IP address. Use commas (,) to separate multiple IP addresses.
  --source_ips
    optional    string    body    Source IP address. Use commas (,) to separate multiple IP addresses.
  --source_ports
    optional    string    body    Source port. Use commas (,) to separate multiple ports.
```

## Examples

1. Run `hcloud DBSS UpdateAuditScopeRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS UpdateAuditScopeRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "db_ids": "value",
    "db_names": "value",
    "db_users": "value",
    "exception_ips": "value",
    "rule_name": "value",
    "source_ips": "value",
    "source_ports": "value"
  },
  "path": {
    "id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS UpdateAuditScopeRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Status. The options are as follows:
    - **SUCCESS**
    - **FAILED**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "SUCCESS"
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
### Error response example (HTTP 401)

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
