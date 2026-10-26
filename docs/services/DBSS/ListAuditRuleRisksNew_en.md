# ListAuditRuleRisksNew

Query a risk rule policy.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/audit/{{instance_id}}/rule/risk`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    **Constraints**
    N/A
    **Range**
    The value is determined by the value of the API for querying the instance list. The value contains 32 to 64 characters.
    **Default Value**
    N/A
  --limit
    optional    string    query    **Definition**
    Number of records queried on each page.
    **Constraints**
    Only integers greater than 0 are supported.
    **Range**
    Greater than 0 and less than or equal to 1000
    **Default Value**
    The default value is 100.
  --name
    optional    string    query    Risk name
  --offset
    optional    string    query    **Definition**:
    Pagination offset. The query starts after the offset of the first data record.
    **Constraints**
    Only integers greater than or equal to 0 are supported.
    **Range**:
    Greater than or equal to 0
    **Default Value**:
    The default value is 0.
  --risk_levels
    optional    string    query    **Definition**:
    Risk level.
    **Constraints**:
    Value range
    **Value range**:
    - LOW
    - MEDIUM
    - HIGH
    - NO_RISK
    **Default value**:
    N/A
  --support_db_classify_rule
    optional    boolean    query    **Definition**:
    Whether risk rules can be displayed by database type.
    **Constraints**:
    Value range
    **Value range**:
    - **true**: supported
    - **false**: not supported
    **Default value**:
    - **false**: not supported
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS ListAuditRuleRisksNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS ListAuditRuleRisksNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "name": "value",
    "offset": "value",
    "risk_levels": "value",
    "support_db_classify_rule": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS ListAuditRuleRisksNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
