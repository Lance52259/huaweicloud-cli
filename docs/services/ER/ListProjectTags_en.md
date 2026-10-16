# ListProjectTags

This API is used to query tags of resources of a specific type.

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/{{resource_type}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
hcloud ER ListProjectTags --cli-profile=profileName --project_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "keys",
      "values": [
        "value"
      ]
    },
    {
      "key": "key3",
      "values": [
        "value3",
        "value33"
      ]
    },
    {
      "key": "key1",
      "values": [
        "value1"
      ]
    },
    {
      "key": "key2",
      "values": [
        "value2",
        "value22"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
