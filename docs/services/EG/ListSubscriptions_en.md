# ListSubscriptions

This API is used to obtain the event subscription list. An event channel can be specified.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/subscriptions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --channel_id
    optional    string    query    ID of the event channel.
  --connection_id
    optional    string    query    ID of the connection.
  --enterprise_project_id
    optional    string    query    ID of an enterprise project used for creating a subscription.
  --fuzzy_name
    optional    string    query    Name of the event subscription. It is used for fuzzy match.
  --limit
    optional    integer    query    Number of records displayed on each page. The value must be within the range [1, 1000].
  --name
    optional    string    query    Name of the event subscription. It is used for exact match.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --sort
    optional    string    query    Sorting mode of the query results.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG ListSubscriptions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG ListSubscriptions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "channel_id": "value",
    "connection_id": "value",
    "enterprise_project_id": "value",
    "fuzzy_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EG ListSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records.
  size
    integer    Number of records displayed on the current page.
  items.[N].id
    string    Subscription ID.
  items.[N].name
    string    Subscription name.
  items.[N].description
    string    Description of the subscription.
  items.[N].type
    string    Subscription type.
  items.[N].status
    string    Status.
  items.[N].channel_id
    string    ID of the event channel.
  items.[N].channel_name
    string    Name of the event channel.
  items.[N].used.[N].resource_id
    string    Associated resource ID.
  items.[N].used.[N].owner
    string    Management tenant account.
  items.[N].used.[N].description
    string    Description.
  items.[N].sources.[N].id
    string    ID of the event subscription source.
  items.[N].sources.[N].name
    string    Name of the event subscription source.
  items.[N].sources.[N].provider_type
    string    Provider type of the event subscription source.
  items.[N].sources.[N].detail
    object    List of event subscription source parameters.
  items.[N].sources.[N].filter
    object    Filtering rule of the event subscription source.
  items.[N].sources.[N].created_time
    string    Time when the event subscription is created.
  items.[N].sources.[N].updated_time
    string    Time when the event subscription is updated.
  items.[N].targets.[N].id
    string    ID of the event subscription target.
  items.[N].targets.[N].name
    string    Name of the event subscription target.
  items.[N].targets.[N].provider_type
    string    Provider type of the event subscription target.
  items.[N].targets.[N].connection_id
    string    Connection ID used by the event subscription target.
  items.[N].targets.[N].detail
    object    List of event subscription target parameters.
  items.[N].targets.[N].kafka_detail.topic
    string    Topic.
  items.[N].targets.[N].kafka_detail.keyTransform.type
    string    Type of the key value rule.
  items.[N].targets.[N].kafka_detail.keyTransform.value
    string    Key value rule. This parameter is mandatory when type is VARIABLE or CONSTANT.
  items.[N].targets.[N].kafka_detail.keyTransform.template
    string    Key value rule template. This parameter is mandatory when type is VARIABLE.
  items.[N].targets.[N].smn_detail.urn
    string    Specifies the topic URN.
  items.[N].targets.[N].smn_detail.agency_name
    string    Agency name.
  items.[N].targets.[N].smn_detail.subject_transform.type
    string    Type of the title rule.
  items.[N].targets.[N].smn_detail.subject_transform.value
    string    Title rule.
  items.[N].targets.[N].smn_detail.subject_transform.template
    string    Title rule template. This parameter is mandatory when type is set to VARIABLE.
  items.[N].targets.[N].eg_detail.target_project_id
    string    Target project ID.
  items.[N].targets.[N].eg_detail.target_channel_id
    string    Target channel ID.
  items.[N].targets.[N].eg_detail.target_region
    string    Target region.
  items.[N].targets.[N].eg_detail.cross_region
    boolean    Indicates whether cross-region feature is enabled.
  items.[N].targets.[N].eg_detail.cross_account
    boolean    Indicates whether cross-account feature is enabled.
  items.[N].targets.[N].eg_detail.agency_name
    string    Agency name.
  items.[N].targets.[N].apigw_detail.url
    string    Target URL.
  items.[N].targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].is_value_secret
    boolean    Whether to encrypt the value.
  items.[N].targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].key
    string    Header key.
  items.[N].targets.[N].apigw_detail.invocation_http_parameters.header_parameters.[N].value
    string    Header value.
  items.[N].targets.[N].retry_times
    integer    Number of retries.
  items.[N].targets.[N].transform.type
    string    Type of the transform rule.
  items.[N].targets.[N].transform.value
    string    For a constant type rule, the field is the constant content definition.
    For a variable type rule, the field is a variable definition and the content must be a JSON object string.
    A maximum of 100 variables are supported, and nested structures are not supported.
    The variable name can contain a maximum of 64 characters. Only letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. It must start with a letter or digit and cannot start with HC..
    The variable value expression can be a constant or JSONPath expression. The string length cannot exceed 1024 characters.
  items.[N].targets.[N].transform.template
    string    Template definition of the rule content when the rule is of the variable type. Defined variables can be referenced.
  items.[N].targets.[N].dead_letter_queue.type
    string    Queue type.
  items.[N].targets.[N].dead_letter_queue.instance_id
    string    Instance ID.
  items.[N].targets.[N].dead_letter_queue.connection_id
    string    Connection ID.
  items.[N].targets.[N].dead_letter_queue.topic
    string    Topic.
  items.[N].targets.[N].created_time
    string    Time when the event subscription is created.
  items.[N].targets.[N].updated_time
    string    Time when the event subscription is updated.
  items.[N].created_time
    string    Time when the trigger is created.
  items.[N].updated_time
    string    Time when the trigger is updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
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
  ],
  "size": 1,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
