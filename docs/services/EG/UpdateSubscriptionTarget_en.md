# UpdateSubscriptionTarget

This API is used to update the target of an event subscription.

- Service: EG (EG)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/subscriptions/{{subscription_id}}/targets/{{target_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subscription_id
    required    string    path    ID of the event subscription.
  --target_id
    required    string    path    ID of the event subscription target.
  --enterprise_project_id
    optional    string    query    ID of an enterprise project used for creating a subscription.
  --name
    required    string    body    Name of the event subscription target.
  --provider_type
    required    string    body    Provider type of the event subscription target.
  --transform.type
    required    string    body    Type of the transform rule.
  --apigw_detail.invocation_http_parameters.header_parameters.[N].is_value_secret
    optional    boolean    body    Whether to encrypt the value.
  --apigw_detail.invocation_http_parameters.header_parameters.[N].key
    optional    string    body    Header key.
  --apigw_detail.invocation_http_parameters.header_parameters.[N].value
    optional    string    body    Header value.
  --apigw_detail.url
    optional    string    body    Target URL.
  --connection_id
    optional    string    body    Connection ID used by the event subscription target.
  --dead_letter_queue.connection_id
    optional    string    body    Connection ID.
  --dead_letter_queue.instance_id
    optional    string    body    Instance ID.
  --dead_letter_queue.topic
    optional    string    body    Topic.
  --dead_letter_queue.type
    optional    string    body    Queue type.
  --detail
    optional    object    body    List of event target parameters for the subscription. The total length cannot exceed 1,024 bytes after serialization. This field is mandatory for function (urn, invoke_type, and agency_name), function flow (workflow_id and agency_name), and webhook (url) targets. An agency name must be specified for a function or function flow.
  --eg_detail.agency_name
    optional    string    body    Agency name.
  --eg_detail.cross_account
    optional    boolean    body    Indicates whether cross-account feature is enabled.
  --eg_detail.cross_region
    optional    boolean    body    Indicates whether cross-region feature is enabled.
  --eg_detail.target_channel_id
    optional    string    body    Target channel ID.
  --eg_detail.target_project_id
    optional    string    body    Target project ID.
  --eg_detail.target_region
    optional    string    body    Target region.
  --id
    optional    string    body    Subscription target ID. The value must be globally unique. Only lowercase letters, digits, and hyphens (-) are allowed. It must start with a letter or digit. In the subscription update scenario, if the subscription target with the specified ID exists, the subscription target is updated. Otherwise, the subscription target is created. If no ID is specified, the system automatically generates an ID when creating the subscription target. If an ID is specified, the ID is used as the subscription target ID. This field is ignored when the subscription target is updated.
  --kafka_detail.keyTransform.template
    optional    string    body    Key value rule template. This parameter is mandatory when type is VARIABLE.
  --kafka_detail.keyTransform.type
    optional    string    body    Type of the key value rule.
  --kafka_detail.keyTransform.value
    optional    string    body    Key value rule. This parameter is mandatory when type is VARIABLE or CONSTANT.
  --kafka_detail.topic
    optional    string    body    Topic.
  --retry_times
    optional    integer    body    Number of retries.
  --smn_detail.agency_name
    optional    string    body    Agency name.
  --smn_detail.subject_transform.template
    optional    string    body    Title rule template. This parameter is mandatory when type is set to VARIABLE.
  --smn_detail.subject_transform.type
    optional    string    body    Type of the title rule.
  --smn_detail.subject_transform.value
    optional    string    body    Title rule.
  --smn_detail.urn
    optional    string    body    Specifies the topic URN.
  --transform.template
    optional    string    body    Template definition of the rule content when the rule is of the variable type. Defined variables can be referenced.
  --transform.value
    optional    string    body    For a constant type rule, the field is the constant content definition.
    For a variable type rule, the field is a variable definition and the content must be a JSON object string.
    A maximum of 100 variables are supported, and nested structures are not supported.
    The variable name can contain a maximum of 64 characters. Only letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. It must start with a letter or digit and cannot start with HC..
    The variable value expression can be a constant or JSONPath expression. The string length cannot exceed 1024 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG UpdateSubscriptionTarget --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG UpdateSubscriptionTarget --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
  },
  "path": {
    "project_id": "value",
    "subscription_id": "value",
    "target_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EG UpdateSubscriptionTarget --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
