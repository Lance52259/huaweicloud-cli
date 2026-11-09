# BatchDeleteFirewallTags

This API is used to delete tags from a specified network ACL in batches. This is an idempotent API. If some tags to be deleted do not exist, the deletion is considered to be successful by default. The character set of the tags will not be checked. When you delete tags, the tag structure cannot be missing, and the key cannot be left blank or be an empty string.

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/firewalls/{{firewall_id}}/tags/delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --firewall_id
    required    string    path    The unique ID of a network ACL.
    The value is a string in UUID format.
    The network ACL with a given ID must exist.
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

Run `hcloud VPC BatchDeleteFirewallTags/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC BatchDeleteFirewallTags/v3 --skeleton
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
    "firewall_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC BatchDeleteFirewallTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
