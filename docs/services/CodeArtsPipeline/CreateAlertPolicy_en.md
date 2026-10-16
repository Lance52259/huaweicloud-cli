# CreateAlertPolicy

Creating a Pipeline Alert Policy

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v5/{{tenant_id}}/api/alert/policies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --tenant_id
    required    string    path    TenantID
  --createTime
    optional    integer    body    **Definition:**
    Creation time.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --domainId
    optional    string    body    **Definition:**
    Tenant ID.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --isDefault
    optional    boolean    body    **Definition:**
    Whether it is the default policy.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: It is the default policy.
    - **false**: It is not the default policy.
    **Default value**:
    N/A
  --name
    optional    string    body    **Definition:**
    Policy name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --policyId
    optional    string    body    **Definition:**
    Policy ID.
    **Constraints**:
    Required during update, not required during creation.
    **Value range**:
    N/A
    **Default value**:
    N/A
  --projectId
    optional    string    body    **Definition:**
    Project ID.
    **Constraints**:
    Not used currently.
    **Value range**:
    N/A
    **Default value**:
    N/A
  --rules.[N].isEnabled
    optional    boolean    body    **Definition:**
    Whether it is enabled.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: Enabled.
    - **false**: Disabled.
    **Default value**:
    N/A
  --rules.[N].ruleType
    optional    string    body    **Definition:**
    Rule type.
    **Constraints**:
    N/A
    **Value range**:
    - **CONCURRENCY**: Concurrency.
    - **FAIL_COUNT**: Failure count.
    - **QUEUE_BACKLOG**: Queue backlog.
    **Default value**:
    N/A
  --rules.[N].severity
    optional    string    body    **Definition:**
    Severity level.
    **Constraints**:
    N/A
    **Value range**:
    - **GENERAL**: General.
    - **WARNING**: Warning.
    - **MAJOR**: Major.
    **Default value**:
    N/A
  --rules.[N].thresholdValue
    optional    integer    body    **Definition:**
    Threshold value.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. Run `hcloud CodeArtsPipeline CreateAlertPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline CreateAlertPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "createTime": 1,
    "domainId": "value",
    "isDefault": true,
    "name": "value",
    "policyId": "value",
    "projectId": "value",
    "rules": [
      {
        "isEnabled": true,
        "ruleType": "value",
        "severity": "value",
        "thresholdValue": 1
      }
    ]
  },
  "path": {
    "tenant_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline CreateAlertPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "createTime": 1698067319814,
  "domainId": "ce8df55870164338a72d7e828a966a2a",
  "isDefault": false,
  "name": "AlertPolicyTest",
  "policyId": "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6",
  "rules": [
    {
      "isEnabled": true,
      "ruleType": "CONCURRENCY",
      "severity": "WARNING",
      "thresholdValue": 10
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
