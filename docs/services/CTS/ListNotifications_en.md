# ListNotifications

This API is used to query a key event notification.

- Service: CTS (CTS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/notifications/{{notification_type}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --notification_type
    required    string    path    Notification type.
  --notification_name
    optional    string    query    Notification name. If this parameter is not specified, all key event notifications configured in your tenant account are returned.
```

## Examples

```bash
hcloud CTS ListNotifications --cli-profile=profileName --project_id=value --notification_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  notifications.[N].notification_name
    string    Notification name.
  notifications.[N].operation_type
    string    Operation type.
    Possible options include **complete** and **customized**.
    If you choose **complete**, notifications will be sent when any supported operation occurs on any of the connected cloud services.
    If you choose "customized", notifications will be sent when operations defined in **operations** occur.
  notifications.[N].agency_name
    string    Name of a cloud service agency.
  notifications.[N].operations.[N].service_type
    string    Cloud service. The value must be the acronym of a cloud service that has been connected with CTS. It is a word composed of uppercase letters.
    For cloud services that have been connected with CTS, see section "Supported Services and Operations" in the *Cloud Trace Service User Guide*.
  notifications.[N].operations.[N].resource_type
    string    Resource type.
  notifications.[N].operations.[N].trace_names.[N]
    array<string>    Trace name.
  notifications.[N].notify_user_list.[N].user_group
    string    IAM user group.
  notifications.[N].notify_user_list.[N].user_list.[N]
    array<string>    IAM users.
  notifications.[N].status
    string    Notification status. Possible options include **enabled** and **disabled**.
  notifications.[N].topic_id
    string    Topic URN or function URN.          -To obtain the Topic URN, call the SMN API for querying topics. Example URN: **urn:smn:regionId:f96188c7ccaf4ffba0c9aa149ab2bd57:test_topic_v2**          -To obtain the function URN, call the FunctionGraph API for querying functions. Example URN: **urn:fss:xxxxxxxxx:7aad83af3e8d42e99ac194e8419e2c9b:function:default:test**
  notifications.[N].notification_id
    string    Unique notification ID.
  notifications.[N].notification_type
    string    Notification type identified based on **topic_id**. Possible options include **smn** (SMN) and **fun** (FunctionGraph).
  notifications.[N].project_id
    string    Project ID.
  notifications.[N].create_time
    integer    Timestamp when a notification was created.
  notifications.[N].filter.condition
    string    Relationship between conditions.
    - AND indicates that a rule takes effect after all filtering criteria are met.
    - OR indicates that a rule takes effect when one of the filtering criteria is met.
  notifications.[N].filter.is_support_filter
    boolean    Whether to enable the advanced filter.
  notifications.[N].filter.rule.[N]
    array<string>    Advanced filter criteria rule. Example: **key != value**. The format is *field* *rule* *value*.- Field options: **api_version**, **code**, **trace_rating**, **trace_type**, **resource_id**, and **resource_name**.- Rule: **!=** or **=**.- Value: **api_version**: **^(a-zA-Z0-9_-.){1,64}$**; **code**: 1–256 characters; **trace_rating** enumeration: **normal**, **warning**, **incident**; **trace_type** enumeration: **ConsoleAction**, **ApiCall**, **SystemAction**; **resource_id**: 1–350 characters; **resource_name**: 1–256 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "notifications": [
    {
      "create_time": 1633933167385,
      "notification_id": "0b98e1c2-2fd6-4e33-a355-f9e12eaab88a",
      "notification_name": "test2",
      "notification_type": "smn",
      "notify_user_list": [
        {
          "user_group": "admin",
          "user_list": [
            "test1",
            "test2"
          ]
        },
        {
          "user_group": "CTS view",
          "user_list": [
            "test3",
            "test4"
          ]
        }
      ],
      "operation_type": "customized",
      "operations": [
        {
          "resource_type": "tracker",
          "service_type": "CTS",
          "trace_names": [
            "createTracker"
          ]
        },
        {
          "resource_type": "notification",
          "service_type": "CTS",
          "trace_names": [
            "deleteNotification",
            "updateNotification"
          ]
        },
        {
          "resource_type": "pe",
          "service_type": "AOM",
          "trace_names": [
            "createPolicyGroup",
            "updatePolicyGroup",
            "deletePolicyGroup"
          ]
        }
      ],
      "project_id": "24edf66e79d04187acb99a463e610764",
      "status": "enabled",
      "topic_id": "urn:smn:{regionid}:24edf66e79d04187acb99a463e610764:test"
    },
    {
      "create_time": 1633924057706,
      "notification_id": "6d4a09bb-aa8e-40db-9e87-0d5e203823a8",
      "notification_name": "test1",
      "notification_type": "smn",
      "notify_user_list": [
        {
          "user_group": "admin",
          "user_list": [
            "test1",
            "test2"
          ]
        },
        {
          "user_group": "CTS view",
          "user_list": [
            "test3",
            "test4"
          ]
        }
      ],
      "operation_type": "complete",
      "operations": [],
      "project_id": "24edf66e79d04187acb99a463e610764",
      "status": "disabled"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
