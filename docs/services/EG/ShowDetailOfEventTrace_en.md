# ShowDetailOfEventTrace

This API is used to view details about delivering an event from the source to the target.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/events/trace/detail/{{trace_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --trace_id
    required    string    path    Unique event ID.
  --channel_id
    required    string    query    Channel ID.
```

## Examples

```bash
hcloud EG ShowDetailOfEventTrace --cli-profile=profileName --project_id=value --trace_id=value --channel_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  eventId
    string    Event ID.
  eventSource
    string    Event source.
  eventType
    string    Event type.
  receiveTime
    string    Receiving time.
  channelId
    string    Channel ID.
  channelName
    string    Channel name.
  deliverList.[N].subscriptionId
    string    Subscription ID, which is globally unique.
  deliverList.[N].subscriptionName
    string    Subscription name.
  deliverList.[N].successCounts
    integer    The number of successful deliveries.
  deliverList.[N].failCounts
    integer    The number of failed deliveries.
  deliverList.[N].allDeliverTimes
    integer    Total number of deliveries.
  deliverList.[N].deliverTargetList.[N].deliverTargetId
    string    Delivery target ID, that is, the event target ID.
  deliverList.[N].deliverTargetList.[N].deliverTargetName
    string    Delivery target name, that is, the event target name.
  deliverList.[N].deliverTargetList.[N].deliverStatus
    string    Delivery status. Options: SUCCESS or FAILED.
  deliverList.[N].deliverTargetList.[N].deliverDetailList.[N].deliverTime
    string    Delivery time. Format: yyyy/mm/dd xx:yy:zz
  deliverList.[N].deliverTargetList.[N].deliverDetailList.[N].deliverStatus
    string    Delivery status. Options: SUCCESS or FAILED.
  deliverList.[N].deliverTargetList.[N].deliverDetailList.[N].deliverConsuming
    string    Time spent in the delivery. Unit: ms.
  deliverList.[N].deliverTargetList.[N].deliverDetailList.[N].deliverRspCode
    string    Delivery response code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "channelId": "65688f41-81d4-479f-bd8f-9727e7595128",
  "channelName": "default",
  "deliverList": [
    {
      "allDeliverTimes": 7,
      "deliverTargetList": [
        {
          "deliverDetailList": [
            {
              "deliverConsuming": 1679049458706,
              "deliverRspCode": "",
              "deliverStatus": "FAILED",
              "deliverTime": "2023-03-17 18:37:38"
            },
            {
              "deliverConsuming": 0,
              "deliverRspCode": "",
              "deliverStatus": "FAILED",
              "deliverTime": "2023-03-17 18:37:38"
            },
            {
              "deliverConsuming": 0,
              "deliverRspCode": "",
              "deliverStatus": "FAILED",
              "deliverTime": "2023-03-17 18:37:38"
            },
            {
              "deliverConsuming": 0,
              "deliverRspCode": "",
              "deliverStatus": "FAILED",
              "deliverTime": "2023-03-17 18:37:38"
            },
            {
              "deliverConsuming": 0,
              "deliverRspCode": "",
              "deliverStatus": "FAILED",
              "deliverTime": "2023-03-17 18:37:38"
            },
            {
              "deliverConsuming": 0,
              "deliverRspCode": "",
              "deliverStatus": "FAILED",
              "deliverTime": "2023-03-17 18:37:38"
            },
            {
              "deliverConsuming": 0,
              "deliverRspCode": "",
              "deliverStatus": "FAILED",
              "deliverTime": "2023-03-17 18:37:38"
            }
          ],
          "deliverStatus": "fail",
          "deliverTargetId": "2ae78b38-46c5-4f64-a1d3-0fc6b0b9324e",
          "deliverTargetName": "HC.FunctionGraph"
        }
      ],
      "failCounts": 1,
      "subscriptionId": "83799a5c-4e3e-49e5-b2cf-a5aa38758ee0",
      "subscriptionName": "subscription-03us",
      "successCounts": 0
    }
  ],
  "eventId": "21637dd2-c4af-46e9-a4ba-f21b71deaa82",
  "receiveTime": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
