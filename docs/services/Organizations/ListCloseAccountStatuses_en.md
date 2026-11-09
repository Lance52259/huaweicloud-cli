# ListCloseAccountStatuses

This API is used to query the CloseAccount requests in the specified state for an organization. This API can be called only from the organization's management account or a delegated administrator account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/close-account-status`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --states
    optional    array    query    List of one or more states that you want to include in the response. If this parameter is not present, all requests are included in the response.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Organizations ListCloseAccountStatuses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations ListCloseAccountStatuses --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "states": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Organizations ListCloseAccountStatuses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  close_account_statuses.[N].account_id
    string    Unique ID of an account.
  close_account_statuses.[N].created_at
    string    Date and time when the CloseAccount request was made.
  close_account_statuses.[N].updated_at
    string    Date and time when the status of CloseAccount request was updated.
  close_account_statuses.[N].organization_id
    string    Unique ID of an organization.
  close_account_statuses.[N].state
    string    Status of the CloseAccount request. pending_closure indicates that the account is being closed. suspended indicates that the account has been closed.
  close_account_statuses.[N].failure_reason
    string    Reason for a request failure.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "close_account_statuses": [
    {
      "account_id": "0a6d25d23900d45c0faac010e0fb4de0",
      "created_at": "2022-08-24T06:41:15Z",
      "failure_reason": "string",
      "organization_id": "o-awjp43m7bz3b8jgy5v61jrfwakt3og8w",
      "state": "pending_closure",
      "updated_at": "2022-08-24T06:41:15Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
