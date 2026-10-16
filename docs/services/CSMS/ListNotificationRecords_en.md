# ListNotificationRecords

Query all event notification records that have been triggered in the last three months.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/csms/notification-records`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CSMS ListNotificationRecords --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  records.[N].event_name
    string    Secret name.
  records.[N].trigger_event_type
    string    Event types.
    - SECRET_VERSION_CREATED: version creation
    - SECRET_VERSION_EXPIRED: The version has expired.
    - SECRET_ROTATED: secret rotation
    - SECRET_DELETED: secret deletion
    - SECRET_ROTATED_FAILED: secret rotation failed.
  records.[N].create_time
    integer    Time when an event notification record is created. The value is a timestamp, that is, the total number of seconds from January 1, 1970 to the time specified by this parameter.
  records.[N].secret_name
    string    Secret name
  records.[N].secret_type
    string    Secret type.
    - COMMON: Common secret (default) stores sensitive information in the application system.
    - RDS: RDS secrets. RDS secrets are used to store RDS account information.(This value is no longer supported and is replaced by RDS-FG.)
    - RDS-FG：RDS secrets. RDS secrets are used to store RDS account information.
    - GaussDB-FG：TaurusDB secrets. TaurusDB secrets are used to store TaurusDB account information.
  records.[N].notification_target_name
    string    Name of the object to which the event notification is sent.
  records.[N].notification_target_id
    string    ID of the object to which the event notification is sent.
  records.[N].notification_content
    string    Content of the event notification
  records.[N].notification_status
    string    Event notification status.
    
    - SUCCESS：Event notification succeeded.
    - FAIL：Event notification failed.
    - INVALID：The event notification configuration topic information is invalid or incorrect, and the notification cannot be triggered.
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
  "records": [
    {
      "create_time": 1581507580000,
      "event_name": "demo-event",
      "notification_content": "{\"eventName\":\"TestEvent20221112\",\"eventType\":\"SECRET_VERSION_EXPIRED\",\"eventTime\":\"2023-04-14T20:25:10.126Z\",\"data\":{\"secretId\":\"fde3d6ba-cb31-40b0-b6c4-78757050f8c8\",\"secretName\":\"Secret20230325\",\"createTime\":\"2023-03-22T20:43:04.000Z\",\"updateTime\":\"2023-04-14T20:18:29.000Z\",\"versionId\":\"v18\",\"versionExpireTime\":\"2023-03-29T17:07:23.000Z\"}}",
      "notification_status": "SUCCESS",
      "notification_target_id": "urn:smn:cn-north-4:SecertExpirationTest",
      "notification_target_name": "SecertExpirationNotificationTest",
      "secret_name": "demo-secret",
      "secret_type": "COMMON",
      "trigger_event_type": "SECRET_VERSION_EXPIRED"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
