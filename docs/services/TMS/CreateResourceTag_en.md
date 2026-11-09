# CreateResourceTag

·	The tag management service needs to use this API to manage tags of multiple instances of the cloud service and delete tags on resources. 
·	A resource can have a maximum of 20 tags. 
·	A batch operation involves a maximum of 20 resources.

- Service: TMS (TMS)
- API Version: v1
- Request: `POST /v1.0/resource-tags/batch-create`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resources.[N].resource_id
    required    string    body    Specifies the resource ID.
  --resources.[N].resource_type
    required    string    body    Specifies the resource type.
  --tags.[N].key
    required    string    body    Specifies the tag key.
    The value can contain up to 36 characters including letters, numbers, hyphens (-), and underscores (_).
  --tags.[N].value
    required    string    body    Specifies the tag value.The value can contain up to 43 characters including letters, numbers, periods (.), hyphens (-), and underscores (_). It can be an empty string.
  --project_id
    optional    string    body    Specifies the project ID. This parameter is mandatory when **resource_type** is a region-specific service.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud TMS CreateResourceTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud TMS CreateResourceTag --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "project_id": "string",
    "resources": [
      {
        "resource_id": "string",
        "resource_type": "string"
      }
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud TMS CreateResourceTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  failed_resources.[N].resource_id
    string    Specifies the resource ID.
  failed_resources.[N].resource_type
    string    Specifies the resource type.
  failed_resources.[N].error_code
    string    Specifies the error code.
  failed_resources.[N].error_msg
    string    Specifies the error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failed_resources": [
    {
      "error_code": "TMS.0002",
      "error_msg": "Bad request",
      "resource_id": "e1eb7c40cbea4c8389cde527594a306d",
      "resource_type": "disk"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
