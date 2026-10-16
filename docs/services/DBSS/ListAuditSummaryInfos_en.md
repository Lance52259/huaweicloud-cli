# ListAuditSummaryInfos

Querying Audit Summary Information

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v2/{{project_id}}/audit/summary/info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    string    query    **Definition**:
    Number of records queried on each page.
    ** Restrictions**:
    Only integers greater than 0 are supported.
    **Range**:
    Greater than 0 and less than or equal to 10000
    ** Default value**:
    The default value is 100.
  --offset
    optional    string    query    **Definition**:
    Pagination offset. The query starts after the offset of the first data record.
    ** Restrictions**:
    Only integers greater than or equal to 0 are supported.
    **Range**:
    Greater than or equal to 0
    ** Default value**:
    The default value is 0.
```

## Examples

```bash
hcloud DBSS ListAuditSummaryInfos --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  project_id
    string    Project ID
  audit_duration
    integer    Audit duration
  total_sql
    integer    Total statements
  total_risk
    integer    Total risk
  today_sql
    integer    Today's statements
  today_risk
    integer    Today's risk
  today_session
    integer    Today's session
  update_time
    integer    Update time.
  data_list.[N].id
    integer    ID
  data_list.[N].status
    string    Status. The value can be:
    - 1: success
    - 2: failure
  data_list.[N].project_id
    string    Project ID
  data_list.[N].instance_id
    integer    Instance ID
  data_list.[N].instance_name
    string    Instance name
  data_list.[N].audit_duration
    integer    Audit duration
  data_list.[N].total_sql
    integer    Total statements
  data_list.[N].total_risk
    integer    Total risk
  data_list.[N].today_sql
    integer    Today's statements
  data_list.[N].today_risk
    integer    Today's risk
  data_list.[N].today_session
    integer    Today's session
  data_list.[N].update_time
    integer    Update time.
  data_list.[N].reserve1
    string    Reserved word 1
  data_list.[N].reserve2
    string    Reserved word 2
  total
    integer    Total number of license files
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "audit_duration": 99423,
  "data_list": [
    {
      "audit_duration": 99423,
      "id": 235049,
      "instance_id": 5542,
      "instance_name": "DBSS-mysql8-test",
      "project_id": "b9351f98c724428794ba7d105fa3558d",
      "reserve1": null,
      "reserve2": null,
      "status": "1",
      "today_risk": 0,
      "today_session": 0,
      "today_sql": 0,
      "total_risk": 380,
      "total_sql": 3537,
      "update_time": 1712570404093
    },
    {
      "audit_duration": 0,
      "id": 235050,
      "instance_id": 5550,
      "instance_name": "DBSS-Q1-test",
      "project_id": "b9351f98c724428794ba7d105fa3558d",
      "reserve1": null,
      "reserve2": null,
      "status": "1",
      "today_risk": 0,
      "today_session": 0,
      "today_sql": 0,
      "total_risk": 36,
      "total_sql": 148,
      "update_time": 1712570404138
    }
  ],
  "project_id": "b9351f98c724428794ba7d105fa3558d",
  "today_risk": 4354,
  "today_session": 4350,
  "today_sql": 4354,
  "total": 2,
  "total_risk": 1597508,
  "total_sql": 120267839,
  "update_time": 1712570404644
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
