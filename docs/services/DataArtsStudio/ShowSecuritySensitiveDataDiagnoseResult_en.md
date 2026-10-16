# ShowSecuritySensitiveDataDiagnoseResult

This API is used to query the diagnosis result of the sensitive data protection module.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/diagnose/sensitive-data`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
```

## Examples

```bash
hcloud DataArtsStudio ShowSecuritySensitiveDataDiagnoseResult --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Diagnosis task ID
  scanning
    boolean    Whether a scan is in progress
  check_time
    integer    Last check time
  classification.result
    string    Diagnosis result.
    * NO_RISK
    * MEDIUM_RISK
    * HIGH_RISK
    * NOT_SCANNED
  classification.security_level
    boolean    Whether data security levels have been configured
  classification.classification
    boolean    Whether data classifications have been configured
  rule.result
    string    Diagnosis result.
    * NO_RISK
    * MEDIUM_RISK
    * HIGH_RISK
    * NOT_SCANNED
  rule.count
    integer    Number of risky issues
  rule.abnormal_info.[N].name
    string    Security level name
  rule.abnormal_info.[N].level
    string    Security level
  masking.result
    string    Diagnosis result.
    * NO_RISK
    * MEDIUM_RISK
    * HIGH_RISK
    * NOT_SCANNED
  masking.count
    integer    Number of tables for which no masking task has been configured
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_time": 1716435728000,
  "classification": {
    "classification": true,
    "result": "NO_RISK",
    "security_level": true
  },
  "masking": {
    "count": 0,
    "result": "NO_RISK"
  },
  "rule": {
    "abnormal_info": [
      {
        "level": "3",
        "name": "yyy"
      },
      {
        "level": "8",
        "name": "Top secret"
      }
    ],
    "count": 2,
    "result": "HIGH_RISK"
  },
  "scanning": false,
  "task_id": "695e9ea4dd864e55b5dbdd91ad61ebd0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
