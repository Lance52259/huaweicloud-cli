# ShowCreateAccountStatus

This API is used to query the status of the asynchronous request to create an account. This API can be called only from the organization's management account or a delegated administrator account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/create-account-status/{{create_account_status_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --create_account_status_id
    required    string    path    ID value that uniquely identifies a CreateAccount request.
```

## Examples

```bash
hcloud Organizations ShowCreateAccountStatus --cli-profile=profileName --create_account_status_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_account_status": {
    "account_id": "0a6d25d23900d45c0faac010e0fb4de0",
    "account_name": "paas_iam_573331",
    "completed_at": "2022-08-24T06:41:15Z",
    "created_at": "2022-08-24T06:41:15Z",
    "failure_reason": "string",
    "id": "h-awjp43m7bz3b8jgy5v61jrfwakt3og8w",
    "state": "in_progress"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
