# ChangeAssociatedResourceOpenStatus

Enable or disable tag propagation

- Service: TMS (TMS)
- API Version: v1
- Request: `PUT /v2/tms/associated-resources/status`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --status
    required    string    body    status
```

## Examples

```bash
hcloud TMS ChangeAssociatedResourceOpenStatus --cli-profile=profileName --status=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    status
  errors.[N].error_code
    string    error code
  errors.[N].error_msg
    string    error message
  errors.[N].setting_name
    string    Rule setting name
  errors.[N].region_id
    string    region ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errors": [
    {
      "error_code": "TMS.0002",
      "error_msg": "Failed to disable function model.",
      "region_id": "cn-north-7",
      "setting_name": "rule:AssociatePublicip-DisassociatePublicip-TagServer:Ecs-Cloudservers:Vpc-Publicips"
    }
  ],
  "status": "enabled"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
