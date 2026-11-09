# UpdateNotification

This API is used to modify a key event notification. The notification ID carried in the request must be valid.

- Service: CTS (CTS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/notifications`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --notification_id
    required    string    body    Notification ID.
  --notification_name
    required    string    body    Notification name.
  --operation_type
    required    string    body    Operation type.
    Possible options include **complete** and **customized**.
    If you choose **complete**, notifications will be sent when any supported operation occurs on any of the connected cloud services.
    If you choose "customized", notifications will be sent when operations defined in **operations** occur.
  --status
    required    string    body    Notification status. Possible options include **enabled** and **disabled**.
  --agency_name
    optional    string    body    Name of a cloud service agency.
    If this parameter is set to cts_admin_trust, a cloud service agency named cts_admin_trust is automatically created during key event notification modification.
  --filter.condition
    optional    string    body    Relationship between conditions.
    - AND indicates that a rule takes effect after all filtering criteria are met.
    - OR indicates that a rule takes effect when one of the filtering criteria is met.
  --filter.is_support_filter
    optional    boolean    body    Whether to enable the advanced filter.
  --filter.rule.[N]
    optional    array<string>    body    Advanced filter criteria rule. Example: **key != value**. The format is *field* *rule* *value*.- Field options: **api_version**, **code**, **trace_rating**, **trace_type**, **resource_id**, and **resource_name**.- Rule: **!=** or **=**.- Value: **api_version**: **^(a-zA-Z0-9_-.){1,64}$**; **code**: 1–256 characters; **trace_rating** enumeration: **normal**, **warning**, **incident**; **trace_type** enumeration: **ConsoleAction**, **ApiCall**, **SystemAction**; **resource_id**: 1–350 characters; **resource_name**: 1–256 characters.
  --notify_user_list.[N].user_group
    optional    string    body    IAM user group.
  --notify_user_list.[N].user_list.[N]
    optional    array<string>    body    IAM users.
  --operations.[N].resource_type
    optional    string    body    Resource type.
  --operations.[N].service_type
    optional    string    body    Cloud service. The value must be the acronym of a cloud service that has been connected with CTS. It is a word composed of uppercase letters.
    For cloud services that have been connected with CTS, see section "Supported Services and Operations" in the *Cloud Trace Service User Guide*.
  --operations.[N].trace_names.[N]
    optional    array<string>    body    Trace name.
  --topic_id
    optional    string    body    Topic URN or function URN. This parameter is mandatory when **status** is set to **enabled**.          -To obtain the Topic URN, call the SMN API for querying topics. Example URN: **urn:smn:regionId:f96188c7ccaf4ffba0c9aa149ab2bd57:test_topic_v2**          -To obtain the function URN, call the FunctionGraph API for querying functions. Example URN: **urn:fss:xxxxxxxxx:7aad83af3e8d42e99ac194e8419e2c9b:function:default:test**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CTS UpdateNotification --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CTS UpdateNotification --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_name": "cts_admin_trust",
    "filter": {
      "condition": "AND",
      "is_support_filter": true,
      "rule": [
        {}
      ]
    },
    "notification_id": "string",
    "notification_name": "string",
    "notify_user_list": [
      {
        "user_group": "string",
        "user_list": [
          {}
        ]
      }
    ],
    "operation_type": "customized",
    "operations": [
      {
        "resource_type": "string",
        "service_type": "string",
        "trace_names": [
          {}
        ]
      }
    ],
    "status": "enabled",
    "topic_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CTS UpdateNotification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  notification_name
    string    Notification name.
  operation_type
    string    Operation type.
    Possible options include **complete** and **customized**.
    If you choose **complete**, notifications will be sent when any supported operation occurs on any of the connected cloud services.
    If you choose "customized", notifications will be sent when operations defined in **operations** occur.
  agency_name
    string    Name of a cloud service agency.
  operations.[N].service_type
    string    Cloud service. The value must be the acronym of a cloud service that has been connected with CTS. It is a word composed of uppercase letters.
    For cloud services that have been connected with CTS, see section "Supported Services and Operations" in the *Cloud Trace Service User Guide*.
  operations.[N].resource_type
    string    Resource type.
  operations.[N].trace_names.[N]
    array<string>    Trace name.
  notify_user_list.[N].user_group
    string    IAM user group.
  notify_user_list.[N].user_list.[N]
    array<string>    IAM users.
  status
    string    Notification status. Possible options include **enabled** and **disabled**.
  topic_id
    string    Topic URN or function URN.          -To obtain the Topic URN, call the SMN API for querying topics. Example URN: **urn:smn:regionId:f96188c7ccaf4ffba0c9aa149ab2bd57:test_topic_v2**          -To obtain the function URN, call the FunctionGraph API for querying functions. Example URN: **urn:fss:xxxxxxxxx:7aad83af3e8d42e99ac194e8419e2c9b:function:default:test**
  notification_id
    string    Unique notification ID.
  notification_type
    string    Notification type identified based on **topic_id**. Possible options include **smn** (SMN) and **fun** (FunctionGraph).
  project_id
    string    Project ID.
  create_time
    integer    Timestamp when a notification was created.
  filter.condition
    string    Relationship between conditions.
    - AND indicates that a rule takes effect after all filtering criteria are met.
    - OR indicates that a rule takes effect when one of the filtering criteria is met.
  filter.is_support_filter
    boolean    Whether to enable the advanced filter.
  filter.rule.[N]
    array<string>    Advanced filter criteria rule. Example: **key != value**. The format is *field* *rule* *value*.- Field options: **api_version**, **code**, **trace_rating**, **trace_type**, **resource_id**, and **resource_name**.- Rule: **!=** or **=**.- Value: **api_version**: **^(a-zA-Z0-9_-.){1,64}$**; **code**: 1–256 characters; **trace_rating** enumeration: **normal**, **warning**, **incident**; **trace_type** enumeration: **ConsoleAction**, **ApiCall**, **SystemAction**; **resource_id**: 1–350 characters; **resource_name**: 1–256 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1634001495876,
  "notification_id": "6d4a09bb-aa8e-40db-9e87-0d5e203823a8",
  "notification_name": "keyOperate_info_cfwy",
  "notification_type": "smn",
  "notify_user_list": [
    {
      "user_group": "admin",
      "user_list": [
        "test",
        "test1"
      ]
    },
    {
      "user_group": "CTS view",
      "user_list": [
        "test2",
        "test3"
      ]
    }
  ],
  "operation_type": "customized",
  "operations": [
    {
      "resource_type": "tracker",
      "service_type": "CTS",
      "trace_names": [
        "createTracker",
        "deleteTraceker"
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
        "deletePolicyGroup",
        "updatePolicyGroup",
        "createPolicyGroup"
      ]
    }
  ],
  "project_id": "24edf66e79d04187acb99a463e610764",
  "status": "enabled",
  "topic_id": "urn:smn:{regionid}:24edf66e79d04187acb99a463e610764:foo"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
