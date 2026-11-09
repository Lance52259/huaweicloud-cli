# CreateNoticeRule

This API is used to create an event notification rule.

- Service: CAE (CAE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cae/notice-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID.
    - When an environment is created, it will be bound with an enterprise project ID.
    - Enter 0 or up to 36 characters in UUID format with hyphens (-).
    - If this parameter is not specified or set to 0, resources in the default enterprise project are queried.
    
    > For details about how to obtain enterprise project IDs and enterprise project features, see [Enterprise Management User Guide](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0126101490.html).
  --api_version
    required    string    body    API version. Fixed value: v1.
  --kind
    required    string    body    API type. Fixed value: NoticeRule.
  --spec.name
    required    string    body    Notification name.
  --spec.notification.endpoint
    required    string    body    Notification endpoint address.
    For an email subscription, the endpoint must be an email address.
    For an SMS subscription, the endpoint is a phone number.
    For a WeChat protocol, obtain the subscription device by referring to https://support.huaweicloud.com/smn_faq/smn_faq_0027.html.
    WeCom is an OBT of SMN. Submit a service ticket to enable it.
  --spec.notification.protocol
    required    string    body    Notification protocol type. Values: Emails, SMS, and WeCom group chat.
  --spec.scope.type
    required    string    body    Type of the effective scope. including environments (for all components in a specified environment), applications (for all components of a specified application), and components (for specified components).
  --spec.trigger_policy.trigger_type
    required    string    body    Trigger type. Options: accumulative or immediately.
  --spec.enable
    optional    boolean    body    Enable or not.
  --spec.event_name
    optional    string    body    Name of the trigger event. Values: Instance scheduling successful, Instance scheduling failed, Health checked, Health check failed, Image pulled, Pull image failed, Container started up, Container startup failed, Volume mounted, Attach volume failed.
  --spec.notification.template
    optional    string    body    Notification template language. Options:
    ZH
    EN
  --spec.scope.applications.[N]
    optional    array<string>    body    List of valid application IDs.
  --spec.scope.components.[N]
    optional    array<string>    body    List of valid component IDs.
  --spec.scope.environments.[N]
    optional    array<string>    body    List of valid environment IDs.
  --spec.trigger_policy.count
    optional    integer    body    Number of trigger times. This parameter needs to be set when accumulative is selected.
  --spec.trigger_policy.operator
    optional    string    body    Comparison operator. The value can be > or >=.
  --spec.trigger_policy.period
    optional    integer    body    Trigger period. This parameter needs to be set when accumulative is selected. The default unit is second. The value can be 5 minutes, 20 minutes, 1 hour, 4 hours, or 24 hours.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CAE CreateNoticeRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE CreateNoticeRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_version": "string",
    "kind": "string",
    "spec": {
      "enable": true,
      "event_name": "Scheduled",
      "name": "string",
      "notification": {
        "endpoint": "string",
        "protocol": "email",
        "template": "ZH"
      },
      "scope": {
        "applications": [
          {}
        ],
        "components": [
          {}
        ],
        "environments": [
          {}
        ],
        "type": "environments"
      },
      "trigger_policy": {
        "count": 0,
        "operator": "\u003e",
        "period": 300,
        "trigger_type": "accumulative"
      }
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CAE CreateNoticeRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  kind
    string    API type. Fixed value: NoticeRule.
  spec.id
    string    Unique ID of a notification rule.
  spec.name
    string    Notification name.
  spec.event_name
    string    Name of the triggered event.
  spec.scope.type
    string    Type of the effective scope. including environments (for all components in a specified environment), applications (for all components of a specified application), and components (for specified components).
  spec.scope.environments.[N]
    array<string>    List of valid environment IDs.
  spec.scope.applications.[N]
    array<string>    List of valid application IDs.
  spec.scope.components.[N]
    array<string>    List of valid component IDs.
  spec.trigger_policy.trigger_type
    string    Trigger type. Options: accumulative or immediately.
  spec.trigger_policy.period
    integer    Trigger period. This parameter needs to be set when accumulative is selected. The default unit is second. The value can be 5 minutes, 20 minutes, 1 hour, 4 hours, or 24 hours.
  spec.trigger_policy.operator
    string    Comparison operator. The value can be > or >=.
  spec.trigger_policy.count
    integer    Number of trigger times. This parameter needs to be set when accumulative is selected.
  spec.notification.protocol
    string    Notification protocol type. Values: Emails, SMS, and WeCom group chat.
  spec.notification.endpoint
    string    Notification endpoint address.
    For an email subscription, the endpoint must be an email address.
    For an SMS subscription, the endpoint is a phone number.
    For a WeChat protocol, obtain the subscription device by referring to https://support.huaweicloud.com/smn_faq/smn_faq_0027.html.
    WeCom is an OBT of SMN. Submit a service ticket to enable it.
  spec.notification.template
    string    Notification template language. Options:
    ZH
    EN
  spec.enable
    boolean    Enable or not.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"NoticeRule\",\n  \"spec\": {\n    \"id\": \"133da017-423c-4e1c-80be-8c8c71c9b84e\",\n    \"name\": \"test\",\n    \"event_name\": \"Started\",\n    \"scope\": {\n      \"type\": \"environments\",\n      \"environments\": [\n        \"f3c12180-b34a-42d8-bb5a-12ba0a6b579e\"\n      ]\n    },\n    \"trigger_policy\": {\n      \"trigger_type\": \"immediately\"\n    },\n    \"notification\": {\n      \"protocol\": \"email\",\n      \"endpoint\": \"123@example.com\"\n      \"template\": \"ZH\"\n    },\n    \"enable\": true\n  }\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
