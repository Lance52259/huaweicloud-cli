# ShowAuditRuleRiskNew

Querying a Specified Risk Rule Policy

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v2/{{project_id}}/audit/{{instance_id}}/rule/risk/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**:
    Risky policy ID. The value can be obtained from the ID field of the API for querying risk rule policies.
    ** Restrictions**:
    N/A
    **Range**:
    The value is subject to the value of the API for querying risk rule policies. The value is a string of 16 to 64 characters.
    ** Default value**:
    N/A
  --instance_id
    required    string    path    ** Parameter description**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    ** Restrictions**:
    N/A
    ** Value range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    ** Default value**:
    N/A
```

## Examples

```bash
hcloud DBSS ShowAuditRuleRiskNew --cli-profile=profileName --project_id=value --id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  rule_id
    string    Risk rule ID
  rule_name
    string    Risk name
  status
    string    Risk rule status. The value can be:
    - OFF: disabled
    - ON: enabled
  action
    string    Operation set, which is separated by commas (,).LOGIN,CREATE_TABLE,CREATE_TABLESPACE,DROP_TABLE, DROP_TABLESPACE,DELETE,INSERT,INSERT_SELECT,SELECT,SELECT_FOR_UPDATE, UPDATE,CREATE_USER,DROP_USER,GRANT,OPERATE ALL
  schemas.[N].schema
    string    Schema name
  schemas.[N].table
    string    Table name
  schemas.[N].column
    string    Column name
  rank
    integer    Risk rule priority. A smaller value indicates a higher priority.
  ignore_case
    boolean    Case insensitive or not.
  risk_level
    string    Risk level. The options are as follows:
    - **LOW**
    - **MEDIUM**
    - **HIGH**
    - NO_RISK
  db_ids
    string    Database ID. Values are separated by commas (,). A single ID can contain up to 256 characters.
  execution_symbol
    string    Relationship between the execution duration and the execution duration threshold. The value can be:
    - GREATER
    - EQUAL
    - LESS
    - GREATER_EQUAL: greater than or equal to
    - LESS_EQUAL: less than or equal to
    - NO_MATCH
  execution_time
    integer    Execution duration threshold
  affect_symbol
    string    Relationship between the number of affected rows and the rows threshold. The value can be:
    - GREATER
    - EQUAL
    - LESS
    - GREATER_EQUAL: greater than or equal to
    - LESS_EQUAL: less than or equal to
    - NO_MATCH
  affect_rows
    integer    Threshold of affected rows
  client_ips
    string    Client IP address segment. The value is in the IP-IP format or IP/XX format. IP address segments are separated by commas (,).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action": "LOGIN,SELECT,INSERT",
  "affect_rows": 30,
  "affect_symbol": "GREATER",
  "client_ips": "192.168.0.1",
  "db_ids": "11111,22222",
  "execution_symbol": "GREATER",
  "execution_time": 10000,
  "ignore_case": false,
  "rank": 6,
  "risk_level": "MEDIUM",
  "rule_id": "AWT0HznX7At9UslqwTfm",
  "rule_name": "risk_rule_name_00",
  "schemas": [
    {
      "column": null,
      "schema": "dbss_audit",
      "table": null
    }
  ],
  "status": "OFF"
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
