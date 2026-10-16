# ShowAuditStatistics

Obtain the risk summary of all the instances of a tenant.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/audit/summary/risk/statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DBSS ShowAuditStatistics --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  db_risk_statistics.[N].db_id
    string    The database record ID.
  db_risk_statistics.[N].db_ip
    string    Database IP address
  db_risk_statistics.[N].db_name
    string    Database name
  db_risk_statistics.[N].high_risk
    integer    Total High Risks
  db_risk_statistics.[N].instance_id
    string    Instance ID
  db_risk_statistics.[N].instance_name
    string    Instance name
  db_risk_statistics.[N].low_risk
    integer    Low-risk quantity
  db_risk_statistics.[N].medium_risk
    integer    Total Medium Risks
  db_risk_statistics.[N].risk_rule.[N].count
    integer    Quantity
  db_risk_statistics.[N].risk_rule.[N].rule_name
    string    Rule Name
  db_risk_statistics.[N].risk_rule.[N].rule_name_english
    string    Rule Name (En)
  db_risk_statistics.[N].total_risk
    integer    Total number of risks
  high_risk_total
    integer    Total High Risks
  low_risk_total
    integer    Low-risk quantity
  medium_risk_total
    integer    Total Medium Risks
  project_id
    string    Project ID
  rule_risk_statistics.[N].count
    integer    Quantity
  rule_risk_statistics.[N].instance_risk_count.[N].count
    integer    Risk Count
  rule_risk_statistics.[N].instance_risk_count.[N].db_id
    string    Database ID
  rule_risk_statistics.[N].instance_risk_count.[N].db_ip
    string    Database IP
  rule_risk_statistics.[N].instance_risk_count.[N].db_name
    string    Database Name
  rule_risk_statistics.[N].instance_risk_count.[N].instance_id
    string    Instance ID
  rule_risk_statistics.[N].instance_risk_count.[N].instance_name
    string    Instance Name
  rule_risk_statistics.[N].rule_name
    string    Rule name.
  unsupported_audit_infos.audit_infos.[N].audit_version
    string    Instance Version
  unsupported_audit_infos.audit_infos.[N].server_name
    string    Instance Name
  unsupported_audit_infos.support_version
    string    Supported Versions
  update_time
    integer    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "db_risk_statistics": [
    {
      "db_id": "fTZDOpgB2XtjGzFKOmK4",
      "db_ip": "10.0.147.151",
      "db_name": "zyb-test",
      "high_risk": 11,
      "instance_id": "003a3add086d5617bb0e416eac5bfffd",
      "instance_name": "DBSS-chen2504-DoNotDelete",
      "low_risk": 0,
      "medium_risk": 1,
      "risk_rule": [
        {
          "count": 11,
          "rule_name": "Dirty table abnormal enable test",
          "rule_name_english": "Dirty table abnormal enable test"
        },
        {
          "count": 1,
          "rule_name": "UNION Query SQL Injection",
          "rule_name_english": "UNION_QUERY"
        }
      ],
      "total_risk": 12
    }
  ],
  "high_risk_total": 11,
  "low_risk_total": 0,
  "medium_risk_total": 1,
  "project_id": "b9351f98c724428794ba7d105fa3558d",
  "rule_risk_statistics": [
    {
      "count": 11,
      "instance_risk_count": [
        {
          "count": 11,
          "db_id": "fTZDOpgB2XtjGzFKOmK4",
          "db_ip": "10.0.147.151",
          "db_name": "zyb-test",
          "instance_id": "003a3add086d5617bb0e416eac5bfffd",
          "instance_name": "DBSS-chen2504-DoNotDelete"
        }
      ],
      "rule_name": "Dirty table abnormal enable test"
    }
  ],
  "unsupported_audit_infos": {
    "audit_infos": [],
    "support_version": "23.11.14.095000"
  },
  "update_time": 1753427747773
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
