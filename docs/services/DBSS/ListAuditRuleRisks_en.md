# ListAuditRuleRisks

Querying a Risk Rule Policy

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/{{instance_id}}/dbss/audit/rule/risk`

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
  --name
    optional    string    query    Risk name
  --risk_levels
    optional    string    query    Risk level. The options are as follows:
    - **LOW**
    - **MEDIUM**
    - **HIGH**
    - NO_RISK
```

## Examples

```bash
hcloud DBSS ListAuditRuleRisks --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  rules.[N].id
    string    Risk rule ID
  rules.[N].name
    string    Risk rule name
  rules.[N].type
    string    Risk rule type. The options are as follows:
    - LOGIN
    - OPERATE
  rules.[N].feature
    string    Risk rule characteristics
  rules.[N].status
    string    Risk rule status. The value can be:
    - ON: enabled
    - OFF: disabled
  rules.[N].rank
    integer    Risk rule priority. A smaller value indicates a higher priority.
  rules.[N].risk_level
    string    Risk level. The options are as follows:
    - **LOW**
    - **MEDIUM**
    - **HIGH**
    - **NO_RISK**
  rules.[N].rule_type
    string    Rule type. The options are as follows:
    - **SYSTEM**
    - **CUSTOMIZE**
  total
    integer    Total number.
  customize_total
    integer    Number of custom rules
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rules": [
    {
      "feature": "CLIENT[Any]OPERATE[[SELECT]OBJECT[Any]",
      "id": "xX4W2ngBo47GiyUSBeOy",
      "name": "Database_drag_detection",
      "rank": -1,
      "risk_level": "HIGH",
      "status": "ON",
      "type": "OPERATE"
    },
    {
      "feature": "CLIENT[Any]OPERATE[[SELECT]OBJECT[Any]",
      "id": "xn4W2ngBo47GiyUSBeP4",
      "name": "Database_Slow_SQL_Detection",
      "rank": -2,
      "risk_level": "LOW",
      "status": "ON",
      "type": "OPERATE"
    }
  ],
  "total": 2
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
