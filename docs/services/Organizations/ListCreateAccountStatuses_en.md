# ListCreateAccountStatuses

This API is used to query the account creation requests in the specified state for an organization. This API can be called only from the organization's management account or a delegated administrator account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/create-account-status`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    Maximum number of results on a page.
  --marker
    optional    string    query    Pagination marker.
  --states.[N]
    optional    array<string>    query    List of one or more states that you want to include in the response. If this parameter is not present, all requests are included in the response.
```

## Examples

1. Run `hcloud Organizations ListCreateAccountStatuses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations ListCreateAccountStatuses --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "states.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud Organizations ListCreateAccountStatuses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_account_statuses": [
    {
      "account_id": "0a6d25d23900d45c0faac010e0fb4de0",
      "account_name": "paas_iam_573331",
      "completed_at": "2022-08-24T06:41:15Z",
      "created_at": "2022-08-24T06:41:15Z",
      "failure_reason": "string",
      "id": "h-awjp43m7bz3b8jgy5v61jrfwakt3og8w",
      "state": "in_progress"
    }
  ],
  "page_info": {
    "current_count": 100,
    "next_marker": "ou-taowxgy4xbme6m4x3c2iijbxw7yj8fcw"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
