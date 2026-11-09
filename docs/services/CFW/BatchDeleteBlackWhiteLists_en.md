# BatchDeleteBlackWhiteLists

This API is used to delete blacklist or whitelist items in batches.

- Service: CFW (CFW)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/black-white-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --list_ids.[N]
    required    array<string>    body    **Definition**
    Blacklist/Whitelist ID
    **Constraints**
    N/A
     **Range**
    N/A
    **Default Value**
    N/A
  --list_type
    required    integer    body    **Definition**
    List type.
    **Constraints**
    N/A
    **Range**
    **4**: blacklist
    **5**: whitelist
    **Default Value**
    N/A
  --object_id
    required    string    body    **Definition**
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the API for querying firewall instances. In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If the value of **type** is **0**, **object_id** is the protected object ID on the Internet border. If the value of **type** is **1**, **object_id** is the protected object ID on the VPC border. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
    **Constraints**
    N/A
     **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW BatchDeleteBlackWhiteLists --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW BatchDeleteBlackWhiteLists --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "list_ids": [
      {}
    ],
    "list_type": 0,
    "object_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW BatchDeleteBlackWhiteLists --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N]
    array<string>    **Definition**
    IDs of blacklist and whitelist items to be deleted in batches.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    "1662d45b-8a39-4119-b905-c429ad038cf0"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
