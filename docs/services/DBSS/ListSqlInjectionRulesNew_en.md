# ListSqlInjectionRulesNew

Querying SQL Injection Rule Policies

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/audit/{{instance_id}}/rule/sqls`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --page
    optional    integer    body    Current page
  --risk_levels
    optional    string    body    Risk level. The options are as follows:
    - **HIGH**
    - **MEDIUM**
    - **LOW**
    - NO_RISK
  --size
    optional    integer    body    Page size.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS ListSqlInjectionRulesNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS ListSqlInjectionRulesNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "page": 1,
    "risk_levels": "HIGH",
    "size": 10
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS ListSqlInjectionRulesNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  rules.[N].id
    string    SQL rule ID
  rules.[N].name
    string    SQL rule name
  rules.[N].status
    string    Rule status. The options are as follows:
    - ON: enabled
    - OFF: disabled
  rules.[N].risk_level
    string    Risk level. The options are as follows:
    - **HIGH**
    - **MEDIUM**
    - **LOW**
  rules.[N].type
    string    Risk type. The options are as follows:
    - **SYSTEM**
    - **CUSTOMIZE**
  rules.[N].rank
    integer    Priority. A smaller value indicates a higher priority.
  rules.[N].feature
    string    SQL command feature
  rules.[N].regex
    string    Regular expression.
  total
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rules": [
    {
      "feature": "Regular expression",
      "id": "zX4W2ngBo47GiyUSBuNs",
      "name": "MySQL error based SQL injection",
      "rank": 1,
      "regex": "((.*)?(select)\\s+[0-9]+\\s+from\\s+\\(\\s*select\\s+count(.*)?(concat)\\s*(.*)?(from)\\s*(information_schema.tables)(.*)?(group)\\s+(by)(.*)?)",
      "risk_level": "HIGH",
      "status": "ON",
      "type": "SYSTEM"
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
