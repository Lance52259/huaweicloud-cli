# ListP2cVpnGatewayJobs

list resource jobs

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/p2c-vpn-gateways/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  jobs.[N].id
    string    Specifies the job ID.
  jobs.[N].resource_id
    string    Specifies a resource ID.
  jobs.[N].job_type
    string    Specifies the job type.
  jobs.[N].status
    string    Specifies the job status.
  jobs.[N].created_at
    string    Specifies the creation time.
  jobs.[N].expected_time_seconds
    integer    Specifies the estimated remaining execution time, unit:s.
  jobs.[N].finished_at
    string    Specifies the completion time.
  jobs.[N].error_message
    string    Specifies the error information.
  jobs.[N].sub_jobs.[N].id
    string    Specifies the sub job ID.
  jobs.[N].sub_jobs.[N].job_type
    string    Specifies the sub job type.
  jobs.[N].sub_jobs.[N].status
    string    Specifies the sub job status.
  jobs.[N].sub_jobs.[N].expected_time_seconds
    integer    Specifies the estimated remaining execution time, unit:s.
  jobs.[N].sub_jobs.[N].created_at
    string    Specifies the creation time.
  jobs.[N].sub_jobs.[N].finished_at
    string    Specifies the completion time.
  jobs.[N].sub_jobs.[N].error_message
    string    Specifies the error information.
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
