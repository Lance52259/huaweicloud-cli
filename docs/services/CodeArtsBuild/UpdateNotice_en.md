# UpdateNotice

Sending Asynchronous Notifications When Updating Resource Types

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `POST /v3/jobs/notice/{{job_id}}/update`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --job_id
    required    string    path    ID of the created task [Obtaining the build task list of the project] (https://support.huaweicloud.com/api-codeci/ShowJobListByProjectId.html);
    A 32-digit string of digits and letters at the end of the browser URL when you edit the build task.
  --enabled_event_type_names.[N]
    required    array<string>    body    Types of Enabled Notifications
  --notice_type
    required    string    body    Notification Type
  --param_config
    optional    string    body    Notification Parameter Configuration
  --send_switch
    optional    string    body    Whether to enable message notifications.
  --use_project_notice
    optional    string    body    Whether to use project-level message notification Settings.
```

## Examples

1. Run `hcloud CodeArtsBuild UpdateNotice --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild UpdateNotice --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enabled_event_type_names": [
      {}
    ],
    "notice_type": "value",
    "param_config": "value",
    "send_switch": "value",
    "use_project_notice": "value"
  },
  "path": {
    "job_id": "value"
  }
}
```

```bash
hcloud CodeArtsBuild UpdateNotice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    An error message is returned.
  error
    string    An error message is returned.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "job_id": "db8467d972cc47f7a1bd2a3a3e77596a"
  },
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
