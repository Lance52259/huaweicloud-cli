# BatchCreateTag

This API is used to batch add or delete tags for a specific instance.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Resource ID
  --resource_type
    required    string    path    **Definition**
    Resource type.
    **Constraints**
    N/A
    **Range**
    - DNS-public_zone: Public zone
    - DNS-private_zone: Private zone
    - DNS-public_recordset: Record set of a public zone
    - DNS-private_recordset: Record set of a private zone
    - DNS-ptr_record: PTR record
    
    **Default Value**
    N/A
  --action
    required    string    body    Operation. The value can be **create** or **delete** (case sensitive).
  --tags.[N].key
    required    string    body    **Definition**
    The tag key.
    **Range**
    - Cannot be left blank.
    - Must be unique for each resource.
    - Contains up to 128 characters.
    - Cannot start or end with a space, or start with **_sys_**. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  --tags.[N].value
    optional    string    body    **Definition**
    The tag value.
    **Range**
    - Can be left blank.
    - Can contain a maximum of 255 characters.
    - Only letters, digits, spaces, and the following special characters are allowed: _.:/=+-@
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS BatchCreateTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS BatchCreateTag --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS BatchCreateTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
