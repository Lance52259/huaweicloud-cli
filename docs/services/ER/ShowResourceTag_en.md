# ShowResourceTag

This API is used to query tags of resources of a specific type.

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/{{resource_type}}/{{resource_id}}/tags`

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
    required    string    path    - instance: Enterprise router
    - route-table: Route table
    - vpc-attachment: VPC attachment
    - vgw-attachment: Virtual gateway attachment
    - peering-attachment: Peering connection attachment
    - vpn-attachment: VPN gateway attachment
    - attachments: All attachment types
```

## Examples

```bash
hcloud ER ShowResourceTag --cli-profile=profileName --project_id=value --resource_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Tag key. The value can contain a maximum of 36 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_).
  tags.[N].value
    string    Tag value. The value can contain a maximum of 43 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), underscores (_), periods (.).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key2",
      "value": "value2"
    },
    {
      "key": "key1",
      "value": "value1"
    },
    {
      "key": "key3",
      "value": "value3"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
