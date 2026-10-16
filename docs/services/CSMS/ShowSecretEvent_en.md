# ShowSecretEvent

This API is used to query information about a specified event.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/csms/events/{{event_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --event_name
    required    string    path    Name of an event notification.
```

## Examples

```bash
hcloud CSMS ShowSecretEvent --cli-profile=profileName --project_id=value --event_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  event.name
    string    Event notification name.
  event.event_id
    string    Indicates the resource identifier of the event notification.
  event.event_types.[N]
    array<string>    Basic event list of the event notification. The basic event types are as follows:
    - SECRET_VERSION_CREATED: version creation
    - SECRET_VERSION_EXPIRED: The version has expired.
    - SECRET_ROTATED: secret rotation
    - SECRET_DELETED: secret deletion
    - SECRET_ROTATED_FAILED: secret rotation failed.
    - The basic event types contained in the list must be unique.
  event.state
    string    Event notification status. The options are as follows:
              **ENABLED**
              **DISABLED**
  event.create_time
    integer    Time when an event notification is created. The value is a timestamp, that is, the total number of seconds from January 1, 1970 to the time specified by this parameter.
  event.update_time
    integer    Last update time of the event notification. The value is a timestamp, that is, the total number of seconds from January 1, 1970 to the time.
  event.notification.target_type
    string    Type of the object to which an event notification is sent.
  event.notification.target_id
    string    ID of the object to which the event notification is sent.
  event.notification.target_name
    string    Name of the object to which the event notification is sent.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "event": {
    "create_time": 1581507580000,
    "event_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
    "event_types": [
      "SECRET_VERSION_EXPIRED"
    ],
    "name": "event-test",
    "notification": {
      "target_id": "urn:smn:cn-north-4:SecertExpirationTest",
      "target_name": "SecertExpirationNotificationTest",
      "target_type": "SMN"
    },
    "state": "ENABLED",
    "update_time": 1581507580000
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
