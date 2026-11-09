# ListAuditReports

Query reports

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/audit/{{instance_id}}/reports/list`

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
  --page
    required    integer    body    Current page
  --size
    required    integer    body    Number of records on each page.
  --name
    optional    string    body    Report name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS ListAuditReports --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS ListAuditReports --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "name": "string",
    "page": 0,
    "size": 0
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
hcloud DBSS ListAuditReports --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  reports.[N].report.db_ids
    string    The database record ID.
  reports.[N].report.db_names
    string    Database name
  reports.[N].report.end_time
    string    End time
  reports.[N].report.finish_time
    string    Completion time
  reports.[N].report.format
    string    Format. The value can be:
    - pdf: PDF file
    - zip: ZIP file
  reports.[N].report.id
    string    Report ID
  reports.[N].report.name
    string    Report name.
  reports.[N].report.percentum
    integer    Progress
  reports.[N].report.start_time
    string    Start time
  reports.[N].report.template_type
    string    Report type.
    - PDF
    - ZIP
  reports.[N].report.type
    string    Period. The options are as follows:
    - AUDIT_REPORT_DAY: day
    - AUDIT_REPORT_WEEK: week
    - AUDIT_REPORT_MONTH: month
    - AUDIT_REPORT_YEAR: year
    - AUDIT_REPORT_REAL_TIME: immediately
  reports.[N].report.url
    string    URL
  total
    integer    Specifies the total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "reports": [
    {
      "report": {
        "db_ids": "",
        "db_names": "",
        "end_time": "2025-08-21 07:03:31",
        "finish_time": "2025-08-21 07:03:56",
        "format": "pdf",
        "id": "ocdwy5gBPj4d6CRt90sh",
        "name": "Database Security General Report",
        "percentum": 100,
        "start_time": "2025-08-20 16:00:00",
        "template_type": "COMPREHENSIVE",
        "type": "AUDIT_REPORT_REAL_TIME",
        "url": "/results/ocdwy5gBPj4d6CRt90sh/download-report"
      }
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
