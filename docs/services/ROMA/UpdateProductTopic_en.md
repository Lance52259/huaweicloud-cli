# UpdateProductTopic

This API is used to modify a product topic.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/link/instances/{{instance_id}}/products/{{product_id}}/topics/{{topic_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --product_id
    required    integer    path    Product ID.
  --topic_id
    required    integer    path    Product topic ID.
  --name
    required    string    body    Topic name. A topic class uses slashes (/) to distinguish class items. The first class is the user-defined version number. The second class is defined as ${deviceId} (wildcard device ID). The third class is the user-defined topic class name. The topic consists of /${version}/${deviceId}/${customizePart}. In brief, the topic class /v1/${deviceId}/customizePart is a set of topics such as /v1/deviceid1/customizePart1 and /v1/deviceid2/customizePart2.
  --permission
    required    integer    body    Topic permission. The options are as follows: 0: publish; 1: subscribe.
  --version
    required    string    body    Version number, which is a string of 2 to 50 characters. The value must start and end with a letter or digit. Only letters, digits, hyphens (-), and dots (.) are allowed.
  --description
    optional    string    body    Description, which contains a maximum of 200 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA UpdateProductTopic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA UpdateProductTopic --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "name": "string",
    "permission": 0,
    "version": "string"
  },
  "path": {
    "instance_id": "value",
    "product_id": 1,
    "project_id": "value",
    "topic_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA UpdateProductTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  description
    string    Description.
  permission
    integer    Topic permission. The options are as follows: 0: publish; 1: subscribe.
  product_id
    integer    Homing product ID.
  topic_id
    integer    Product topic ID.
  topic_name
    string    Topic name.
  version
    string    Version number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "description",
  "permission": 1,
  "product_id": 122888,
  "topic_id": 17,
  "topic_name": "/3.0/${deviceId}/t1",
  "version": "3.0"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Parameter is not valid for operation [romalink.link-product-topic.updateProductTopic]. Parameter is [productId]. Processor is [path].",
  "requestId": "cb39e78a-afd3-4e04-901d-70468b1c23dc-1619602712496-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ROMA.00110006",
  "error_msg": "The resource does not exist. Check whether the resource ID ff38023c-0854-4779-847d-72528e1f5da5 is correct.",
  "requestId": "72b07918-f6a2-4721-81bf-f3fd5486025e-1619663576836-cnnorth7a-P-romalink-service01"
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
