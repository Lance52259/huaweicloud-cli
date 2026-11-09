# CreateSource

This API is used to create a source of a rule.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/link/instances/{{instance_id}}/rules/{{rule_id}}/sources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --rule_id
    required    string    path    Rule ID.
  --product_id
    required    integer    body    Product ID, which is automatically rounded down.
  --topic
    required    string    body    Topic. If the device ID is left empty, the topic is a product-level topic. If the device ID is not left empty, the topic is a device-level topic.
  --contain_device_info
    optional    integer    body    Whether device information is included. 0: yes 1: no
  --device_id
    optional    integer    body    Device ID. The value is automatically rounded down. If this parameter is left blank, all devices are queried.
  --is_base64
    optional    integer    body    Whether the payload uses Base64 encoding. 0: yes 1: no
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateSource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateSource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "contain_device_info": 0,
    "device_id": 0,
    "is_base64": 0,
    "product_id": 0,
    "topic": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "rule_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA CreateSource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  contain_device_info
    integer    Whether device information is included. 0: yes 1: no
  device_id
    integer    Device ID. If this parameter is left blank, all devices are queried.
  device_name
    string    Device name.
  is_base64
    integer    Whether the payload uses Base64 encoding. 0: yes 1: no
  product_id
    integer    Product ID.
  product_name
    string    Product name.
  source_id
    integer    Data source ID at the source.
  topic
    string    Topic. If the device ID is left empty, the topic is a product-level topic. If the device ID is not left empty, the topic is a device-level topic.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "contain_device_info": 0,
  "device_id": 711568,
  "device_name": "device",
  "is_base64": 0,
  "product_id": 122893,
  "product_name": "product",
  "source_id": 35296,
  "topic": "/v1/devices/214/datas"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Parameter is not valid for operation [romalink.link-rulesrc.save]. Parameter is [rule_oid]. Processor is [path].",
  "requestId": "cb39e78a-afd3-4e04-901d-70468b1c23dc-1619602712496-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ROMA.00110006",
  "error_msg": "The resource does not exist. Check whether the resource ID 1 is correct.",
  "requestId": "13984193-ca65-4954-9b7f-4b7d680399d6-1619678681445-cnnorth7a-P-romalink-service01"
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
