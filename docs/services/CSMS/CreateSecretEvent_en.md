# CreateSecretEvent

Creates an event that can be configured on one or more secret objects. When an event is enabled and the basic event type contained in the event is triggered on the secret object, the cloud service sends the corresponding event notification to the notification topic specified by the event.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/csms/events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --event_types.[N]
    required    array<string>    body    Basic event type
  --name
    required    string    body    Name of the event notification to be created.
    Constraint: The value can contain 1 to 64 characters and must match the regular expression: ^[a-zA-Z0-9._-]{1,64}$
  --notification.target_id
    required    string    body    ID of the object to which the event notification is sent.
  --notification.target_name
    required    string    body    Name of the object to which the event notification is sent.
  --notification.target_type
    required    string    body    Type of the object to which an event notification is sent.
  --state
    required    string    body    Indicates whether an event takes effect. Basic event types can be triggered only when the event is enabled.
    Enabled
    Disabled
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSMS CreateSecretEvent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSMS CreateSecretEvent --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "event_types": [
      {}
    ],
    "name": "demo",
    "notification": {
      "target_id": "urn:smn:cn-north-7:dc3b7c85759141a991da17423c0f2068:test-poc",
      "target_name": "test-poc",
      "target_type": "SMN"
    },
    "state": "ENABLED"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSMS CreateSecretEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
      "SECRET_VERSION_CREATED",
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
