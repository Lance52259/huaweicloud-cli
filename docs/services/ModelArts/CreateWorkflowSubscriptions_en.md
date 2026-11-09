# CreateWorkflowSubscriptions

Add the message subscription function for the workflow. When an event subscribed to by a workflow occurs, a notification is generated.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/workflows/{{workflow_id}}/subscriptions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    Workflow ID.
  --topic_urns.[N]
    required    array<string>    body    Topic you have subscribed to.
  --created_at
    optional    string    body    Creation time.
  --entity
    optional    string    body    Subscription entity.
  --events.[N]
    optional    array<string>    body    Events you have subscribed to.
  --subscription_id
    optional    string    body    Unique subscription ID. It is automatically generated when a subscription is created.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateWorkflowSubscriptions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateWorkflowSubscriptions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "created_at": "2020-12-28T14:43:01.118131+08:00",
    "entity": "string",
    "events": [
      {}
    ],
    "subscription_id": "string",
    "topic_urns": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateWorkflowSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  created_at
    string    Creation time.
  subscription_id
    string    Unique subscription ID. It is automatically generated when a subscription is created.
  topic_urns.[N]
    array<string>    Topic you have subscribed to.
  entity
    string    Subscription entity.
  events.[N]
    array<string>    Events you have subscribed to.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "created_at": "2022-11-24T17:30:48.958322+08:00",
  "entity": "238947895793875835893490",
  "events": [
    "*:failed,completed",
    "job_step:stop"
  ],
  "subscription_id": "42e8a77a-512e-4d0e-a56e-4b003db82577",
  "topic_urns": [
    "fengbin26"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
