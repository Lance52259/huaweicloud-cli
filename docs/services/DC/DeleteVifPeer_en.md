# DeleteVifPeer

This API is used to delete a virtual interface. The virtual interface must contain at least one peer. The last peer cannot be deleted. This API is available only in regions that support IPv6. To use this API, contact customer service.

- Service: DC (DC)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/dcaas/vif-peers/{{vif_peer_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vif_peer_id
    required    string    path    Specifies the virtual interface peer ID.
```

## Examples

```bash
hcloud DC DeleteVifPeer --cli-profile=profileName --project_id=value --vif_peer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
