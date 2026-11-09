# ShowDevicesInGroup



- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/link/instances/{{instance_id}}/device-groups/{{group_id}}/devices`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    integer    path    Device group ID.
  --instance_id
    required    string    path    Instance ID.
  --device_name
    optional    string    query    -
  --limit
    optional    integer    query    Number of items displayed on each page. The maximum value is 999. If the value exceeds 999, only 999 items are returned.
  --offset
    optional    integer    query    -
  --product_name
    optional    string    query    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ShowDevicesInGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ShowDevicesInGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "group_id": 1,
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "device_name": "value",
    "limit": 1,
    "offset": 1,
    "product_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ShowDevicesInGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].device_id
    integer    Device ID.
  items.[N].device_name
    string    Device name.
  items.[N].online_status
    integer    Connection status. The options are as follows: 0: disconnected; 1: online; 2: offline.
  items.[N].product_id
    integer    Product ID.
  items.[N].product_name
    string    Product name.
  items.[N].status
    integer    Device status. The options are as follows: 0: enabled; 1: disabled.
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
      "device_id": 1,
      "device_name": "device",
      "online_status": 1,
      "product_id": 1,
      "product_name": "product",
      "status": 0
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
  "error_msg": "Parameter is not valid for operation [romalink.link-device-groups.searchDevicesInGroup]. Parameter is [group_id]. Processor is [path].",
  "requestId": "cb39e78a-afd3-4e04-901d-70468b1c23dc-1619602712496-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Not Found"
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
