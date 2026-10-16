# ShowDetailOfSubscription

This API is used to obtain the details of an event subscription.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/subscriptions/{{subscription_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subscription_id
    required    string    path    ID of the event subscription.
  --enterprise_project_id
    optional    string    query    ID of an enterprise project used for creating a subscription.
```

## Examples

```bash
hcloud EG ShowDetailOfSubscription --cli-profile=profileName --project_id=value --subscription_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Subscription ID.
  name
    string    Subscription name.
  description
    string    Description of the subscription.
  type
    string    Subscription type.
  status
    string    Status.
  channel_id
    string    ID of the event channel.
  channel_name
    string    Name of the event channel.
  used.[N].resource_id
    string    Associated resource ID.
  used.[N].owner
    string    Management tenant account.
  used.[N].description
    string    Description.
  sources.[N].id
    string    ID of the event subscription source.
  sources.[N].name
    string    Name of the event subscription source.
  sources.[N].provider_type
    string    Provider type of the event subscription source.
  sources.[N].detail
    object    List of event subscription source parameters.
  sources.[N].filter
    object    Filtering rule of the event subscription source.
  sources.[N].created_time
    string    Time when the event subscription is created.
  sources.[N].updated_time
    string    Time when the event subscription is updated.
  targets.[N].id
    string    ID of the event subscription target.
  targets.[N].name
    string    Name of the event subscription target.
  targets.[N].provider_type
    string    Provider type of the event subscription target.
  targets.[N].connection_id
    string    Connection ID used by the event subscription target.
  targets.[N].detail
    object    List of event subscription target parameters.
  targets.[N].kafka_detail.topic
    string    Topic.
  targets.[N].kafka_detail.keyTransform.type
    string    Type of the key value rule.
  targets.[N].kafka_detail.keyTransform.value
    string    Key value rule. This parameter is mandatory when type is VARIABLE or CONSTANT.
  targets.[N].kafka_detail.keyTransform.template
    string    Key value rule template. This parameter is mandatory when type is VARIABLE.
  targets.[N].smn_detail.urn
    string    Specifies the topic URN.
  targets.[N].smn_detail.agency_name
    string    Agency name.
  targets.[N].smn_detail.subject_transform.type
    string    Type of the title rule.
  targets.[N].smn_detail.subject_transform.value
    string    Title rule.
  targets.[N].smn_detail.subject_transform.template
    string    Title rule template. This parameter is mandatory when type is set to VARIABLE.
  targets.[N].eg_detail.target_project_id
    string    Target project ID.
  targets.[N].eg_detail.target_channel_id
    string    Target channel ID.
  targets.[N].eg_detail.target_region
    string    Target region.
  targets.[N].eg_detail.cross_region
    boolean    Indicates whether cross-region feature is enabled.
  targets.[N].eg_detail.cross_account
    boolean    Indicates whether cross-account feature is enabled.
  targets.[N].eg_detail.agency_name
    string    Agency name.
  targets.[N].apigw_detail.url
    string    Target URL.
  targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].is_value_secret
    boolean    Whether to encrypt the value.
  targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].key
    string    Header key.
  targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].value
    string    Header value.
  targets.[N].retry_times
    integer    Number of retries.
  targets.[N].transform.type
    string    Type of the transform rule.
  targets.[N].transform.value
    string    For a constant type rule, the field is the constant content definition.
    For a variable type rule, the field is a variable definition and the content must be a JSON object string.
    A maximum of 100 variables are supported, and nested structures are not supported.
    The variable name can contain a maximum of 64 characters. Only letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. It must start with a letter or digit and cannot start with HC..
    The variable value expression can be a constant or JSONPath expression. The string length cannot exceed 1024 characters.
  targets.[N].transform.template
    string    Template definition of the rule content when the rule is of the variable type. Defined variables can be referenced.
  targets.[N].dead_letter_queue.type
    string    Queue type.
  targets.[N].dead_letter_queue.instance_id
    string    Instance ID.
  targets.[N].dead_letter_queue.connection_id
    string    Connection ID.
  targets.[N].dead_letter_queue.topic
    string    Topic.
  targets.[N].created_time
    string    Time when the event subscription is created.
  targets.[N].updated_time
    string    Time when the event subscription is updated.
  created_time
    string    Time when the trigger is created.
  updated_time
    string    Time when the trigger is updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "channel_id": "05649f9a-b324-4920-9c49-156d4cd2e546",
  "channel_name": "channel006",
  "created_time": "2021-12-09 09:00:00",
  "description": "this is a test subscription",
  "id": "23709d68-54d5-423b-a6be-03302e893152",
  "name": "test-subscription",
  "sources": [
    {
      "created_time": "2021-12-09 09:00:00",
      "detail": {
        "name": "name"
      },
      "filter": {
        "data": {
          "count": [
            {
              "op": "NumberIn",
              "values": [
                1,
                2
              ]
            }
          ]
        }
      },
      "id": "3a0eeff2-78a4-4122-dfge-7ty5e37f64er",
      "name": "HC.OBS",
      "provider_type": "OFFICIAL",
      "updated_time": "2021-12-09 09:00:00"
    }
  ],
  "status": "CREATED",
  "targets": [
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
  ],
  "type": "EVENT",
  "updated_time": "2021-12-09 09:00:00",
  "used": [
    {
      "description": "string",
      "owner": "op_svc_obs",
      "resource_id": "23709d68-54d5-423b-a6be-03302e893152"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
