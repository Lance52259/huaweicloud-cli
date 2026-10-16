# ListRecipientsStatus

This API is used to query the status of a recipient.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/reports/emails/search`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --email_address
    required    string    body    Recipient email address. Separate multiple email addresses with semicolons (;).
```

## Examples

```bash
hcloud SecMaster ListRecipientsStatus/v1 --cli-profile=profileName --project_id=value --workspace_id=value --email_address=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].address
    string    Email address.
  [N].confirm_status
    string    Email address status. **FINISH** indicates that the email address is verified. Email addresses in other statuses need to be verified.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "address": "xx@xx.com",
    "confirm_status": "FINISH"
  }
]
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
