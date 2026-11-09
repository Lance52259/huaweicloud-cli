# ShowDliAgency

This API is used to obtain DLI agency information.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v2/{{project_id}}/agency`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DLI ShowDliAgency --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  current_roles.[N]
    array<string>    Existing agency.
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
  version
    string    Version number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current_roles": [
    "ctable_adm",
    "vpc_netadm",
    "ief_adm",
    "dis_adm",
    "smn_adm",
    "obs_adm"
  ],
  "is_success": true,
  "message": "",
  "version": "v2"
}
```
### Error response example (HTTP 400)

```json
{
  "error_cause": "The resource type of the audit log is job, template, or cluster.",
  "error_id": "CS.24002",
  "error_name": "AUDIT_LOG_RESOURCE_TYPE_ERROR",
  "error_suggestion": "Use the correct resource type.",
  "error_time": 1574837373064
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
