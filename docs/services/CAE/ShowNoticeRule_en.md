# ShowNoticeRule

Viewing an Event Notification Rule

- Service: CAE (CAE)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cae/notice-rules/{{rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID.
    - When an environment is created, it will be bound with an enterprise project ID.
    - Enter 0 or up to 36 characters in UUID format with hyphens (-).
    - If this parameter is not specified or set to 0, resources in the default enterprise project are queried.
    
    > For details about how to obtain enterprise project IDs and enterprise project features, see [Enterprise Management User Guide](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0126101490.html).
  --rule_id
    required    string    path    -
```

## Examples

```bash
hcloud CAE ShowNoticeRule --cli-profile=profileName --project_id=value --rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
{
  "api_version": "string",
  "kind": "string",
  "spec": {
    "enable": true,
    "event_name": "string",
    "id": "string",
    "name": "string",
    "notification": {
      "endpoint": "string",
      "protocol": "email",
      "template": "ZH"
    },
    "scope": {
      "applications": [
        "string"
      ],
      "components": [
        "string"
      ],
      "environments": [
        "string"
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
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
