# UpdateSubscriptionSource

This API is used to update the source of an event subscription.

- Service: EG (EG)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/subscriptions/{{subscription_id}}/sources/{{source_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --source_id
    required    string    path    ID of the event subscription source.
  --subscription_id
    required    string    path    ID of the event subscription.
  --enterprise_project_id
    optional    string    query    ID of an enterprise project used for creating a subscription.
  --filter
    required    object    body    Filtering rule of the event subscription source. The total length of this field after serialization cannot exceed 2048 bytes.
  --name
    required    string    body    Name of the event subscription source.
  --provider_type
    required    string    body    Provider type of the event subscription source.
  --detail
    optional    object    body    List of event subscription source parameters. The total length of this field after serialization cannot exceed 1024 bytes.
  --id
    optional    string    body    ID of the subscription source, which must be globally unique. If the subscription source with the specified ID exists, the subscription source is updated. Otherwise, the subscription source is created. If no ID is specified, the system automatically generates an ID when creating the subscription source. Only lowercase letters, digits, and hyphens (-) are allowed. It must start with a letter or digit.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG UpdateSubscriptionSource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG UpdateSubscriptionSource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "detail": {
      "name": "name"
    },
    "filter": {
      "data": {
        "count": [
          {
            "op": "NumberIn",
            "values": [
              1,
              2
            ]
          }
        ]
      }
    },
    "id": "3a0eeff2-78a4-4122-dfge-7ty5e37f64er",
    "name": "HC.OBS",
    "provider_type": "OFFICIAL"
  },
  "path": {
    "project_id": "value",
    "source_id": "value",
    "subscription_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EG UpdateSubscriptionSource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of the event subscription source.
  name
    string    Name of the event subscription source.
  provider_type
    string    Provider type of the event subscription source.
  detail
    object    List of event subscription source parameters.
  filter
    object    Filtering rule of the event subscription source.
  created_time
    string    Time when the event subscription is created.
  updated_time
    string    Time when the event subscription is updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_time": "2021-12-09 09:00:00",
  "detail": {
    "name": "name"
  },
  "filter": {
    "data": {
      "count": [
        {
          "op": "NumberIn",
          "values": [
            1,
            2
          ]
        }
      ]
    }
  },
  "id": "3a0eeff2-78a4-4122-dfge-7ty5e37f64er",
  "name": "HC.OBS",
  "provider_type": "OFFICIAL",
  "updated_time": "2021-12-09 09:00:00"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
