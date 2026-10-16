# ListEventCategories

This API is used to obtain the event type list supported by training management.
This API is used when you need to know the event types supported by training management. Before using this API, ensure that you have logged in and have the permission to access training management. After the operation is complete, the response body contains all supported event types and their descriptions. If you do not have the required permission or the event type information is not configured, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-event-categories`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --flavor_type
    optional    string    query    **Definition**: Flavor type.
    **Constraints**: N/A
    **Range**
    - CPU
    - GPU
    - Ascend
    
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ListEventCategories --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  event-categories.[N].id
    string    **Definition**: event type ID.
    **Range**:
    - **JobStarted**: The job is started.
    - **JobCompleted**: The job is completed.
    - **JobFailed**: The job is failed.
    - **JobTerminated**: The job is terminated.
    - **JobRestarted**: The job is restarted.
    - **JobHanged**: The job is suspected to be suspended.
    - **JobPreempted**: The job is preempted.
  event-categories.[N].name
    string    **Definition**: Event type name.
    **Range**: N/A
  event-categories.[N].description
    string    **Definition**: event type description.
    **Range**: N/A
  event-categories.[N].notification
    boolean    **Definition**: Specifies whether to notify you of events.
    **Range**
    - **true**: You are notified.
    - **false**: You are not notified.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "event-categories": [
    {
      "description": "Job started.",
      "id": "JobStarted",
      "name": "JobStarted",
      "notification": true
    },
    {
      "description": "Job completed.",
      "id": "JobCompleted",
      "name": "JobCompleted",
      "notification": true
    },
    {
      "description": "Job failed.",
      "id": "JobFailed",
      "name": "JobFailed",
      "notification": true
    },
    {
      "description": "Job terminated.",
      "id": "JobTerminated",
      "name": "JobTerminated",
      "notification": false
    },
    {
      "description": "Job restarted.",
      "id": "JobRestarted",
      "name": "JobRestarted",
      "notification": false
    },
    {
      "description": "Job hanged.",
      "id": "JobHanged",
      "name": "JobHanged",
      "notification": true
    },
    {
      "description": "Job preempted.",
      "id": "JobPreempted",
      "name": "JobPreempted",
      "notification": false
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
