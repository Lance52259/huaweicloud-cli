# BatchDeleteSubNetworkInterfaceTags

This API is used to delete tags from a specified supplementary network interface in batches.
This API is idempotent. If the deleted tag does not exist, the deletion is considered successful by default. The tag character set range is not verified during tag deletion. When you delete tags, the tag structure cannot be missing, and the key cannot be left blank or be an empty string.

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/sub-network-interfaces/{{sub_network_interface_id}}/tags/delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --sub_network_interface_id
    required    string    path    **Definition**
    ID of a supplementary network interface.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --tags.[N].key
    required    string    body    Tag key.
    The key of the same resource must be unique.
  --sys_tags.[N].key
    optional    string    body    Tag key.
    The key of the same resource must be unique.
  --sys_tags.[N].value
    optional    string    body    Tag value
  --tags.[N].value
    optional    string    body    Tag value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC BatchDeleteSubNetworkInterfaceTags/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC BatchDeleteSubNetworkInterfaceTags/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "sys_tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "sub_network_interface_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC BatchDeleteSubNetworkInterfaceTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
