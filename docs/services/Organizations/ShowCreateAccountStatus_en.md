# ShowCreateAccountStatus

This API is used to query the status of the asynchronous request to create an account. This API can be called only from the organization's management account or a delegated administrator account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/create-account-status/{{create_account_status_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --create_account_status_id
    required    string    path    ID value that uniquely identifies a CreateAccount request.
```

## Examples

```bash
hcloud Organizations ShowCreateAccountStatus --cli-profile=profileName --create_account_status_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  create_account_status.account_id
    string    Unique ID of the newly created account if any.
  create_account_status.account_name
    string    Account name.
  create_account_status.completed_at
    string    Date and time when the account was created and the request was completed.
  create_account_status.created_at
    string    Date and time when the CreateAccount request was made.
  create_account_status.id
    string    Unique ID of a request. You can get this value from the response to the initial CreateAccount request.
  create_account_status.state
    string    Status of the asynchronous request for creating an account.
  create_account_status.failure_reason
    string    Reason for a request failure.
  create_account_status.failure_detail_msg.error_msg
    string    Error message.
  create_account_status.failure_detail_msg.encoded_authorization_message
    string    Encoded authorization message.
```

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
