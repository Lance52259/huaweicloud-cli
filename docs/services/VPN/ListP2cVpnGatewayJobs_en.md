# ListP2cVpnGatewayJobs

list resource jobs

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/p2c-vpn-gateways/jobs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Specifies the number of records returned on each page during pagination query.
  --marker
    optional    string    query    The value is the creation time of the last resource record on the previous page. If this parameter is left blank, the first page is queried. This parameter must be used together with **limit**.
  --resource_id
    optional    string    query    Specifies a resource ID.
```

## Examples

```bash
hcloud VPN ListP2cVpnGatewayJobs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  jobs
    array    Specifies the job list.
  jobs.created_at
    string    Specifies the creation time.
  jobs.error_message
    string    Specifies the error information.
  jobs.expected_time_seconds
    integer    Specifies the estimated remaining execution time, unit:s.
  jobs.finished_at
    string    Specifies the completion time.
  jobs.id
    string    Specifies the job ID.
  jobs.job_type
    string    Specifies the job type.
  jobs.resource_id
    string    Specifies a resource ID.
  jobs.status
    string    Specifies the job status.
  jobs.sub_jobs
    array    Specifies the sub job list.
  jobs.sub_jobs.created_at
    string    Specifies the creation time.
  jobs.sub_jobs.error_message
    string    Specifies the error information.
  jobs.sub_jobs.expected_time_seconds
    integer    Specifies the estimated remaining execution time, unit:s.
  jobs.sub_jobs.finished_at
    string    Specifies the completion time.
  jobs.sub_jobs.id
    string    Specifies the sub job ID.
  jobs.sub_jobs.job_type
    string    Specifies the sub job type.
  jobs.sub_jobs.status
    string    Specifies the sub job status.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "created_at": "string",
      "error_message": "string",
      "expected_time_seconds": 0,
      "finished_at": "string",
      "id": "string",
      "job_type": "upgrade",
      "resource_id": "string",
      "status": "upgrading",
      "sub_jobs": [
        {
          "created_at": "string",
          "error_message": "string",
          "expected_time_seconds": 0,
          "finished_at": "string",
          "id": "string",
          "job_type": "prepare_resource",
          "status": "init"
        }
      ]
    }
  ],
  "request_id": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
