# SetRiskOperationPolicy

Editing a Risky Operation Policy

- Service: DBSS (DBSS)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/audit/{{instance_id}}/rule/risk/{{id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
    **Constraints**
    N/A
    **Range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    **Default Value**:
    N/A
  --affect_rows
    required    integer    body    Number of rows affected.
  --affect_symbol
    required    string    body    Operator of the number of affected rows. The value can be:
    - GREATER
    - EQUAL
    - LESS
    - GREATER_EQUAL: greater than or equal to
    - LESS_EQUAL: less than or equal to
    - NO_MATCH: not equal to
  --execution_symbol
    required    string    body    Execution duration operator. The options are as follows:
    - GREATER
    - EQUAL
    - LESS
    - GREATER_EQUAL: greater than or equal to
    - LESS_EQUAL: less than or equal to
    - NO_MATCH: not equal to
  --execution_time
    required    integer    body    Execution duration.
  --risk_level
    required    string    body    Risk severity.
    - **LOW**: low
    - **MEDIUM**: medium
    - **HIGH**: high
    - **NO_RISK**: none
  --rule_name
    required    string    body    Rule name.
  --status
    required    string    body    Status.
    - **OFF**: disabled
    - **ON**: enabled
  --action
    optional    string    body    Operation type. Use commas (,) to separate multiple operation types.
  --client_ips
    optional    string    body    Client IP address. Use commas (,) to separate multiple IP addresses.
  --db_ids
    optional    string    body    Database ID. Use commas (,) to separate multiple IDs.
  --exception_ips
    optional    string    body    Exception IP addresses. The IP addresses specified here are not checked for risk matching. Use commas (,) to separate multiple IP addresses.
  --ignore_case
    optional    boolean    body    Case insensitive or not.
  --schemas.[N].column
    optional    string    body    Target field.
  --schemas.[N].schema
    optional    string    body    Destination database.
  --schemas.[N].table
    optional    string    body    Target table.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS SetRiskOperationPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS SetRiskOperationPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "SELECT",
    "affect_rows": 10,
    "affect_symbol": "GREATER",
    "client_ips": "1.1.1.1",
    "db_ids": "ac2ed6dc2c6345af8ea9a53531b251b9in03",
    "exception_ips": "",
    "execution_symbol": "GREATER",
    "execution_time": 10,
    "ignore_case": true,
    "risk_level": "HIGH",
    "rule_name": "string",
    "schemas": [
      {
        "column": "testColumn",
        "schema": "testDB",
        "table": "testTable"
      }
    ],
    "status": "ON"
  },
  "path": {
    "id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS SetRiskOperationPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
