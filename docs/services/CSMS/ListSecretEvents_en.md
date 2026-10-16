# ListSecretEvents

This API is used to query all events created by the current user in the project.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/csms/events`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    string    query    Specifies the number of records on each page.
    Default value: 50
  --marker
    optional    string    query    Indicates the name of the start event for pagination query. If this parameter is left blank, the first page is queried.
```

## Examples

```bash
hcloud CSMS ListSecretEvents --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  events.[N].name
    string    Event notification name.
  events.[N].event_id
    string    Indicates the resource identifier of the event notification.
  events.[N].event_types.[N]
    array<string>    Basic event list of the event notification. The basic event types are as follows:
    - SECRET_VERSION_CREATED: version creation
    - SECRET_VERSION_EXPIRED: The version has expired.
    - SECRET_ROTATED: secret rotation
    - SECRET_DELETED: secret deletion
    - SECRET_ROTATED_FAILED: secret rotation failed.
    - The basic event types contained in the list must be unique.
  events.[N].state
    string    Event notification status. The options are as follows:
              **ENABLED**
              **DISABLED**
  events.[N].create_time
    integer    Time when an event notification is created. The value is a timestamp, that is, the total number of seconds from January 1, 1970 to the time specified by this parameter.
  events.[N].update_time
    integer    Last update time of the event notification. The value is a timestamp, that is, the total number of seconds from January 1, 1970 to the time.
  events.[N].notification.target_type
    string    Type of the object to which an event notification is sent.
  events.[N].notification.target_id
    string    ID of the object to which the event notification is sent.
  events.[N].notification.target_name
    string    Name of the object to which the event notification is sent.
  page_info.next_marker
    string    Query address of the next page (name of the secret at the end of the current page, name of the secret at the start of the next page).
  page_info.previous_marker
    string    Name of the start secret on the current page and name of the end secret on the previous page.
  page_info.current_count
    integer    Number of records returned on this page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "events": [
    {
      "create_time": 1669042498000,
      "event_id": "120eeafd-eca5-4098-8733-c1b369f3a450",
      "event_types": [
        "SECRET_VERSION_CREATED",
        "SECRET_VERSION_EXPIRED",
        "SECRET_VERSION_NEAR_EXPIRY",
        "SECRET_DELETED"
      ],
      "name": "TestEvent1",
      "notification": {
        "target_id": "urn:smn:cn-north-4:dc3b7c85759141a991da17423c0f2068:smn-target-name",
        "target_name": "smn-target-name",
        "target_type": "SMN"
      },
      "state": "ENABLED",
      "update_time": 1669042498000
    },
    {
      "create_time": 1669041491000,
      "event_id": "1d251c99-37d2-4396-86ce-f000d3aa9850",
      "event_types": [
        "SECRET_VERSION_CREATED",
        "SECRET_VERSION_EXPIRED",
        "SECRET_VERSION_NEAR_EXPIRY",
        "SECRET_DELETED"
      ],
      "name": "TestEvent2",
      "notification": {
        "target_id": "urn:smn:cn-north-4:dc3b7c85759141a991da17423c0f2068:smn-target-name",
        "target_name": "smn-target-name",
        "target_type": "SMN"
      },
      "state": "ENABLED",
      "update_time": 1669041491000
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "TestEvent2",
    "previous_marker": "TestEvent3"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
