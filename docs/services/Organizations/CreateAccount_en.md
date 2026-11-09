# CreateAccount

This API is used to create an account. The generated account automatically becomes a member account of the organization holding the account that calls this API. This API can be called only from the organization's management account. The Organizations service creates the required service-linked agency and account-accessed agency in the new account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations/accounts`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Organizations CreateAccount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations CreateAccount --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_name": "OrganizationAccountAccessAgency",
    "description": "string",
    "email": "test@test.com",
    "name": "string",
    "phone": 18700000000,
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Organizations CreateAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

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
