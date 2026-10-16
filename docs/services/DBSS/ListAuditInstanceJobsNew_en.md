# ListAuditInstanceJobsNew

This API is used to query information about an instance creation task.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/audit/{{resource_id}}/jobs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Resource ID. You can obtain the value from resource_id in the API for querying the instance list.
```

## Examples

```bash
hcloud DBSS ListAuditInstanceJobsNew --cli-profile=profileName --project_id=value --resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  jobs.[N].job_id
    string    Task ID.
  jobs.[N].status
    string    Job status. The options are as follows:
    - **SUCCESS**
    - **RUNNING**
    - **FAIL**
    - **INIT**: The task is being initialized.
    - **READY**
  jobs.[N].job_type
    string    Type. (This parameter is deprecated and not used.)
  jobs.[N].server_id
    string    VM ID
  jobs.[N].server_name
    string    VmName
  jobs.[N].resource_id
    string    Resource id
  jobs.[N].begin_time
    integer    Start time
  jobs.[N].end_time
    integer    End time
  jobs.[N].charge_mode
    string    Billing modes.
    - Period: yearly/monthly
    - Demand: pay-per-use
  jobs.[N].error_code
    string    Error Codes
  jobs.[N].fail_reason
    string    Failure cause.
  jobs.[N].ha_id
    string    Protected instance ID. This field has been discarded.
  jobs.[N].ha_name
    string    Protected instance name. This field has been discarded.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "begin_time": 1671519371000,
      "charge_mode": "Demand",
      "end_time": 1671519417000,
      "error_code": null,
      "fail_reason": null,
      "ha_id": null,
      "ha_name": null,
      "job_id": "8abf9647852a1daa01852e517e1a1a0b",
      "job_type": null,
      "resource_id": "2c154fdd-0d43-47b7-9cf1-5236bf6a2ca7",
      "server_id": "0aa8f621-bc19-4822-b66d-7ab9ae3c8693",
      "server_name": "DBSS-qct-1220",
      "status": "SUCCESS"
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
