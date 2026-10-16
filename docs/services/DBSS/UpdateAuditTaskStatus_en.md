# UpdateAuditTaskStatus

Update the status of a tenant audit information summary task.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/audit/summary/{{busi_type}}/task-status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --busi_type
    required    string    path    **Definition**:
    Service type.
    **Constraints**:
    The value is case sensitive and is subject to the value range.
    **Value range**:
    - risk
    - audit: audit instance
    **Default value**:
    N/A
  --oper_type
    required    string    body    Operation type.
    - switch
    - execute: refresh immediately
  --code
    optional    string    body    Operation code. This parameter is mandatory when **operType** is set to **switch**.
    - **on**: enabled
    - **off**: disabled
  --query_begin_time
    optional    integer    body    Query condition: start time
  --query_end_time
    optional    integer    body    Query condition: end time
```

## Examples

1. Run `hcloud DBSS UpdateAuditTaskStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS UpdateAuditTaskStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "code": "value",
    "oper_type": "value",
    "query_begin_time": 1,
    "query_end_time": 1
  },
  "path": {
    "busi_type": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS UpdateAuditTaskStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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
