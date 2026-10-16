# ExecuteSubscriptionOperation

This API is used to enable or disable event subscriptions.

- Service: EG (EG)
- API Version: v1
- Request: `POST /v1/{{project_id}}/subscriptions/operation`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    ID of an enterprise project used for creating a subscription.
  --operation
    optional    string    body    Operation type.
  --subscription_ids.[N]
    optional    array<string>    body    List of subscription IDs. A maximum of 10 subscriptions are supported in batch.
```

## Examples

1. Run `hcloud EG ExecuteSubscriptionOperation --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG ExecuteSubscriptionOperation --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "operation": "value",
    "subscription_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud EG ExecuteSubscriptionOperation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  failed_count
    integer    Number of subscriptions that fail to be operated.
  events.[N].error_code
    string    Error code.
  events.[N].error_msg
    string    Failure cause.
  events.[N].subscription_id
    string    Subscription ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "events": [
    {
      "event_id": "23709d68-54d5-423b-a6be-03302e893152"
    }
  ],
  "failed_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
