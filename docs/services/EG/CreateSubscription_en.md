# CreateSubscription

This API is used to create an event subscription.

- Service: EG (EG)
- API Version: v1
- Request: `POST /v1/{{project_id}}/subscriptions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    ID of an enterprise project used for creating a subscription.
  --channel_id
    required    string    body    ID of the event channel to which the event subscription belongs.
  --name
    required    string    body    Name of the event subscription. The value must be unique under a tenant. Only letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. It must start with a letter or digit.
  --sources.[N].filter
    required    object    body    Filtering rule of the event subscription source. The total length of this field after serialization cannot exceed 2048 bytes.
  --sources.[N].name
    required    string    body    Name of the event subscription source.
  --sources.[N].provider_type
    required    string    body    Provider type of the event subscription source.
  --targets.[N].name
    required    string    body    Name of the event subscription target.
  --targets.[N].provider_type
    required    string    body    Provider type of the event subscription target.
  --targets.[N].transform.type
    required    string    body    Type of the transform rule.
  --description
    optional    string    body    Description of the event subscription.
  --sources.[N].detail
    optional    object    body    List of event subscription source parameters. The total length of this field after serialization cannot exceed 1024 bytes.
  --sources.[N].id
    optional    string    body    ID of the subscription source, which must be globally unique. If the subscription source with the specified ID exists, the subscription source is updated. Otherwise, the subscription source is created. If no ID is specified, the system automatically generates an ID when creating the subscription source. Only lowercase letters, digits, and hyphens (-) are allowed. It must start with a letter or digit.
  --targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].is_value_secret
    optional    boolean    body    Whether to encrypt the value.
  --targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].key
    optional    string    body    Header key.
  --targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].value
    optional    string    body    Header value.
  --targets.[N].apigw_detail.url
    optional    string    body    Target URL.
  --targets.[N].connection_id
    optional    string    body    Connection ID used by the event subscription target.
  --targets.[N].dead_letter_queue.connection_id
    optional    string    body    Connection ID.
  --targets.[N].dead_letter_queue.instance_id
    optional    string    body    Instance ID.
  --targets.[N].dead_letter_queue.topic
    optional    string    body    Topic.
  --targets.[N].dead_letter_queue.type
    optional    string    body    Queue type.
  --targets.[N].detail
    optional    object    body    List of event target parameters for the subscription. The total length cannot exceed 1,024 bytes after serialization. This field is mandatory for function (urn, invoke_type, and agency_name), function flow (workflow_id and agency_name), and webhook (url) targets. An agency name must be specified for a function or function flow.
  --targets.[N].eg_detail.agency_name
    optional    string    body    Agency name.
  --targets.[N].eg_detail.cross_account
    optional    boolean    body    Indicates whether cross-account feature is enabled.
  --targets.[N].eg_detail.cross_region
    optional    boolean    body    Indicates whether cross-region feature is enabled.
  --targets.[N].eg_detail.target_channel_id
    optional    string    body    Target channel ID.
  --targets.[N].eg_detail.target_project_id
    optional    string    body    Target project ID.
  --targets.[N].eg_detail.target_region
    optional    string    body    Target region.
  --targets.[N].id
    optional    string    body    Subscription target ID. The value must be globally unique. Only lowercase letters, digits, and hyphens (-) are allowed. It must start with a letter or digit. In the subscription update scenario, if the subscription target with the specified ID exists, the subscription target is updated. Otherwise, the subscription target is created. If no ID is specified, the system automatically generates an ID when creating the subscription target. If an ID is specified, the ID is used as the subscription target ID. This field is ignored when the subscription target is updated.
  --targets.[N].kafka_detail.keyTransform.template
    optional    string    body    Key value rule template. This parameter is mandatory when type is VARIABLE.
  --targets.[N].kafka_detail.keyTransform.type
    optional    string    body    Type of the key value rule.
  --targets.[N].kafka_detail.keyTransform.value
    optional    string    body    Key value rule. This parameter is mandatory when type is VARIABLE or CONSTANT.
  --targets.[N].kafka_detail.topic
    optional    string    body    Topic.
  --targets.[N].retry_times
    optional    integer    body    Number of retries.
  --targets.[N].smn_detail.agency_name
    optional    string    body    Agency name.
  --targets.[N].smn_detail.subject_transform.template
    optional    string    body    Title rule template. This parameter is mandatory when type is set to VARIABLE.
  --targets.[N].smn_detail.subject_transform.type
    optional    string    body    Type of the title rule.
  --targets.[N].smn_detail.subject_transform.value
    optional    string    body    Title rule.
  --targets.[N].smn_detail.urn
    optional    string    body    Specifies the topic URN.
  --targets.[N].transform.template
    optional    string    body    Template definition of the rule content when the rule is of the variable type. Defined variables can be referenced.
  --targets.[N].transform.value
    optional    string    body    For a constant type rule, the field is the constant content definition.
    For a variable type rule, the field is a variable definition and the content must be a JSON object string.
    A maximum of 100 variables are supported, and nested structures are not supported.
    The variable name can contain a maximum of 64 characters. Only letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. It must start with a letter or digit and cannot start with HC..
    The variable value expression can be a constant or JSONPath expression. The string length cannot exceed 1024 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG CreateSubscription --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG CreateSubscription --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "channel_id": "05649f9a-b324-4920-9c49-156d4cd2e546",
    "description": "this is a test subscription",
    "name": "test-subscription",
    "sources": [
      {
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
        "provider_type": "OFFICIAL"
      }
    ],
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
        "dead_letter_queue": {
          "connection_id": "8516d278-268a-4a8b-8766-9bf9b3302f43",
          "instance_id": "ff0e3f10-fcab-4c3a-84bb-cf5a8b6f7722",
          "topic": "topic",
          "type": "KAFKA"
        },
        "detail": {
          "agency_name": "EG_TARGET_AGENCY",
          "invoke_type": "ASYNC",
          "url": "http://10.213.96.90:8080/t/nodeapp/trigger-hello-nodejs",
          "urn": "urn:fss:cn-north-7:bac852160cc743158936edaab6dda813:function:default:gxtestjava:latest",
          "workflow_id": "86afc904-0019-46c8-baed-0225967c1b98"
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
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EG CreateSubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
