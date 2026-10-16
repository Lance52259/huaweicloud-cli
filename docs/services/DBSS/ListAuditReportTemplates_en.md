# ListAuditReportTemplates

Obtaining a Report Template

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v2/{{project_id}}/audit/{{instance_id}}/reports/templates`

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
    ** Restrictions**:
    N/A
    **Range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    ** Default value**:
    N/A
```

## Examples

```bash
hcloud DBSS ListAuditReportTemplates --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  os_type
    string    OS type
  templates.[N].template.db_ids
    string    Database ID.
  templates.[N].template.db_names
    string    Database name
  templates.[N].template.desc
    string    Description
  templates.[N].template.frequency
    string    Period
  templates.[N].template.group
    string    Type.
    - COMPREHENSIVE: comprehensive report
    - COMPLIANCE: compliance report
    - DB_SPECIAL: database special report
    - CLIENT_SPECIAL: client special report
    - SQL_SPECIAL: SQL
  templates.[N].template.id
    string    Template ID
  templates.[N].template.name
    string    Report template name.
  templates.[N].template.status
    string    Status.
    - **OFF**: disabled
    - **ON**: enabled
  templates.[N].template.type
    string    Report type.
    - COMPREHENSIVE: database security comprehensive report
    - COMPLIANCE: database security compliance report
    - SOX: SOX report
    - PCI: industry standard security report
    - DB_ANALYSIS: database server analysis report
    - CLIENT_IP_ANALYSIS: client IP analysis report
    - SQL_DCL_COMMAND: DCL command report
    - SQL_DDL_COMMAND: DDL command report
    - SQL_DML_COMMAND: DML command report
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "os_type": "amd64",
  "templates": [
    {
      "template": {
        "db_ids": "",
        "db_names": "",
        "desc": "Database Security General Report",
        "frequency": "AUDIT_REPORT_WEEK",
        "group": "COMPREHENSIVE",
        "id": "t8g7LJgBTpKZyZbbeTgS",
        "name": "Database Security General Report",
        "status": "ON",
        "type": "COMPREHENSIVE"
      }
    }
  ]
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
