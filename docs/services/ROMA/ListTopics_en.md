# ListTopics

This API is used to query device topics.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/link/instances/{{instance_id}}/devices/{{device_id}}/topics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --device_id
    required    integer    path    Device ID.
  --instance_id
    required    string    path    Instance ID.
  --is_private
    optional    integer    query    Whether a topic is customized. 0: basic topic 1: customized topic
  --limit
    optional    integer    query    Number of items displayed on each page. The maximum value is 999. If the value exceeds 999, only 999 items are returned.
  --name
    optional    string    query    Topic name.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --topic_permission
    optional    integer    query    Topic permission. 0: publish 1: subscribe
  --topic_type
    optional    integer    query    Topic type. 0: device topic 1: product topic
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListTopics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListTopics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "device_id": 1,
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "is_private": 1,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "topic_permission": 1,
    "topic_type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListTopics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].description
    string    Topic description.
  items.[N].id
    integer    Topic ID.
  items.[N].is_private
    integer    Topic type. The options are as follows: 0: basic topic; 1: custom topic.
  items.[N].name
    string    Topic name.
  items.[N].permission
    integer    Topic permission. The options are as follows: 0: publish; 1: subscribe.
  size
    integer    Number of records displayed on each page.
  total
    integer    Total.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "description": "Device data report",
      "id": 1528605,
      "isPrivate": 0,
      "name": "/v1/devices/device/datas",
      "permission": 0
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Parameter is not valid for operation [romalink.link-device-topics.queryTopics]. Parameter is [deviceOid]. Processor is [path].",
  "requestId": "cb39e78a-afd3-4e04-901d-70468b1c23dc-1619602712496-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ROMA.00110006",
  "error_msg": "The resource does not exist. Check whether the resource ID 1 is correct.",
  "requestId": "624c8be1-39b6-47b7-941d-c159aced368a-1619602544650-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ROMA.00110002",
  "error_msg": "The instance does not exist. project_id: 397cd10b30544c588b2f4a56d83856c4, instance_id: f3bb386a-23ec-47aa-9943-4c60ac658611",
  "request_id": "c8c06d0a-be92-4fdf-9d10-bc20131ab158-1619593104919-cnnorth7a-P-romalink-service01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
