# BatchCreateResourceTags

- Batch add or delete tags for specified instances
- The tags management service needs to use this api to manage instance tags in batches.
- Up to 10 tags on a resource.

- Service: ER (ER)
- API Version: v3
- Request: `POST /v3/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    resource ID
  --resource_type
    required    string    path    tag resource type:
    - instance: enterprise router instance
    - route-table: routing table
    - vpc-attachment: VPC connection
    - vgw-attachment: virtual gateway connection
    - peering-attachment: peering connection (Peering) connections
    - vpn-attachment: VPN gateway connections
    - attachments: all connection types
  --action
    required    string    body    Function description: operation identification
    Ranges:：
    create（create）
    delete（delete）
  --tags.[N].key
    optional    string    body    Tag key. The value can contain a maximum of 36 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_).
  --tags.[N].value
    optional    string    body    Tag value. The value can contain a maximum of 43 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), underscores (_), periods (.).
```

## Examples

1. Run `hcloud ER BatchCreateResourceTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER BatchCreateResourceTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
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

```bash
hcloud ER BatchCreateResourceTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 204)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
