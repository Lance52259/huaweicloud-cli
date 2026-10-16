# ShowDetailOfSubscriptionTarget

This API is used to obtain the details of an event subscription's target.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/subscriptions/{{subscription_id}}/targets/{{target_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subscription_id
    required    string    path    ID of the event subscription.
  --target_id
    required    string    path    ID of the event subscription target.
  --enterprise_project_id
    optional    string    query    ID of an enterprise project used for creating a subscription.
```

## Examples

```bash
hcloud EG ShowDetailOfSubscriptionTarget --cli-profile=profileName --project_id=value --subscription_id=value --target_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of the event subscription target.
  name
    string    Name of the event subscription target.
  provider_type
    string    Provider type of the event subscription target.
  connection_id
    string    Connection ID used by the event subscription target.
  detail
    object    List of event subscription target parameters.
  kafka_detail.topic
    string    Topic.
  kafka_detail.keyTransform.type
    string    Type of the key value rule.
  kafka_detail.keyTransform.value
    string    Key value rule. This parameter is mandatory when type is VARIABLE or CONSTANT.
  kafka_detail.keyTransform.template
    string    Key value rule template. This parameter is mandatory when type is VARIABLE.
  smn_detail.urn
    string    Specifies the topic URN.
  smn_detail.agency_name
    string    Agency name.
  smn_detail.subject_transform.type
    string    Type of the title rule.
  smn_detail.subject_transform.value
    string    Title rule.
  smn_detail.subject_transform.template
    string    Title rule template. This parameter is mandatory when type is set to VARIABLE.
  eg_detail.target_project_id
    string    Target project ID.
  eg_detail.target_channel_id
    string    Target channel ID.
  eg_detail.target_region
    string    Target region.
  eg_detail.cross_region
    boolean    Indicates whether cross-region feature is enabled.
  eg_detail.cross_account
    boolean    Indicates whether cross-account feature is enabled.
  eg_detail.agency_name
    string    Agency name.
  apigw_detail.url
    string    Target URL.
  apigw_detail.invocation_http_parameters.header_parameters.[N].is_value_secret
    boolean    Whether to encrypt the value.
  apigw_detail.invocation_http_parameters.header_parameters.[N].key
    string    Header key.
  apigw_detail.invocation_http_parameters.header_parameters.[N].value
    string    Header value.
  retry_times
    integer    Number of retries.
  transform.type
    string    Type of the transform rule.
  transform.value
    string    For a constant type rule, the field is the constant content definition.
    For a variable type rule, the field is a variable definition and the content must be a JSON object string.
    A maximum of 100 variables are supported, and nested structures are not supported.
    The variable name can contain a maximum of 64 characters. Only letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. It must start with a letter or digit and cannot start with HC..
    The variable value expression can be a constant or JSONPath expression. The string length cannot exceed 1024 characters.
  transform.template
    string    Template definition of the rule content when the rule is of the variable type. Defined variables can be referenced.
  dead_letter_queue.type
    string    Queue type.
  dead_letter_queue.instance_id
    string    Instance ID.
  dead_letter_queue.connection_id
    string    Connection ID.
  dead_letter_queue.topic
    string    Topic.
  created_time
    string    Time when the event subscription is created.
  updated_time
    string    Time when the event subscription is updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apigw_detail": {
    "invocation_http_parameters": {
      "header_parameters": [
        {
          "is_value_secret": false,
          "key": "test-key",
          "value": "test-value"
        }
      ]
    },
    "url": "https://dms.cn-north-4.myhuaweicloud.com/testaaa"
  },
  "connection_id": "456eekj3-778u-4tyu-dfrt-er55e37f667t",
  "created_time": "2021-12-09 09:00:00",
  "dead_letter_queue": {
    "connection_id": "8516d278-268a-4a8b-8766-9bf9b3302f43",
    "instance_id": "ff0e3f10-fcab-4c3a-84bb-cf5a8b6f7722",
    "topic": "topic",
    "type": "KAFKA"
  },
  "detail": {
    "url": "http://10.213.96.90:8080/t/nodeapp/trigger-hello-nodejs"
  },
  "eg_detail": {
    "agency_name": "EG_TARGET_AGENCY",
    "cross_account": true,
    "cross_region": true,
    "target_channel_id": "10a79a30-bd4a-4955-a3ec-d62dc799347b",
    "target_project_id": "c5be311886934b7c8afb4f8970376130",
    "target_region": "cn-north-test"
  },
  "id": "3a0eeff2-78a4-4122-dfge-7ty5e37f64er",
  "kafka_detail": {
    "keyTransform": {
      "template": "string",
      "type": "NONE",
      "value": "string"
    },
    "topic": "8516d278-268a-4a8b-8766-9bf9b3302f43"
  },
  "name": "WEBHOOK",
  "provider_type": "CUSTOM",
  "retry_times": 16,
  "smn_detail": {
    "agency_name": "EG_SMN_PUBLISHER_AGENCY",
    "subject_transform": {
      "template": "string",
      "type": "VARIABLE",
      "value": "string"
    },
    "urn": "urn:smn:cn-north-7:bac852160cc743158936edaab6dda813:122"
  },
  "transform": {
    "template": "{\"contant_boolean\": ${contant_boolean},\"contant_string\": \"${contant_string!\\\"default\\\"}\",\"varaible_string\": \"${contant_boolean}\",\"varaible_json_object\": ${varaible_json_object!\"null\"}}",
    "type": "VARIABLE",
    "value": "{\"contant_boolean\": true,\"contant_string\": \"constant\",\"varaible_string\": \"$.data.string\",\"varaible_json_object\": \"$.data.object\"}"
  },
  "updated_time": "2021-12-09 09:00:00"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
