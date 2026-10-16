# CreateAccount

This API is used to create an account. The generated account automatically becomes a member account of the organization holding the account that calls this API. This API can be called only from the organization's management account. The Organizations service creates the required service-linked agency and account-accessed agency in the new account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations/accounts`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    required    string    body    Account name.
  --agency_name
    optional    string    body    Agency name.
  --description
    optional    string    body    Description message.
  --email
    optional    string    body    Email address.
  --phone
    optional    string    body    Mobile number.
  --tags.[N].key
    optional    string    body    Identifier or name of the tag key.
  --tags.[N].value
    optional    string    body    String value associated with the tag key. You can set the tag value to an empty string, but cannot set it to NULL.
```

## Examples

1. Run `hcloud Organizations CreateAccount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations CreateAccount --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agency_name": "value",
    "description": "value",
    "email": "value",
    "name": "value",
    "phone": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  }
}
```

```bash
hcloud Organizations CreateAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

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
