# UpdateAuditSecurityGroupNew

Modify the security group of an instance.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/audit/security-group`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    body    **Definition**
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    **Constraints**
    N/A
    **Range**
    The value is determined by the value of the API for querying the instance list. The value contains 32 to 64 characters.
    **Default Value**
    N/A
  --securitygroup_ids.[N]
    required    array<string>    body    Security group ID list. Currently, only one ID is supported.
```

## Examples

1. Run `hcloud DBSS UpdateAuditSecurityGroupNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS UpdateAuditSecurityGroupNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_id": "value",
    "securitygroup_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS UpdateAuditSecurityGroupNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Operation result.
    - **success**
    - **failed**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "success"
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
