# ExecuteSubscriptionOperation

This API is used to enable or disable event subscriptions.

- Service: EG (EG)
- API Version: v1
- Request: `POST /v1/{{project_id}}/subscriptions/operation`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG ExecuteSubscriptionOperation --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG ExecuteSubscriptionOperation --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "operation": "DISABLE",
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EG ExecuteSubscriptionOperation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
