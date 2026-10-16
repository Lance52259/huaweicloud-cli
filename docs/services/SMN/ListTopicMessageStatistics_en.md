# ListTopicMessageStatistics

This API is used to query the data sent by a topic. You can query all metering data of the last 31 days.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/{{project_id}}/notifications/topics/{{topic_urn}}/statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --topic_urn
    required    string    path    Unique resource identifier of a topic. To obtain the resource identifier, see [Querying Topics](smn_api_51004.xml).
  --end_time
    required    string    query    End time, expressed as a UTC hour. Metering data for the past 31 days can be queried.
  --start_time
    required    string    query    Start time, expressed as a UTC hour. Metering data for the past 31 days can be queried.
```

## Examples

```bash
hcloud SMN ListTopicMessageStatistics --cli-profile=profileName --project_id=value --topic_urn=value --end_time=value --start_time=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Unique request ID.
  total.sms
    integer    Number of sent messages.
  statistics.[N].count.sms
    integer    Number of sent SMS messages.
  statistics.[N].start_time
    string    Start time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "stringxxxxxxxxxxxxxxx",
  "statistics": [
    {
      "count": {
        "sms": 123
      },
      "start_time": "2025-02-17T16:00:00Z"
    }
  ],
  "total": {
    "sms": 123
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
