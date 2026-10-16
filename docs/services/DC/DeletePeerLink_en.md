# DeletePeerLink

This API is used to delete a peer link between a global DC gateway and an enterprise router.

- Service: DC (DC)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/dcaas/global-dc-gateways/{{global_dc_gateway_id}}/peer-links/{{peer_link_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --global_dc_gateway_id
    required    string    path    Specifies the global DC gateway ID.
  --peer_link_id
    required    string    path    Specifies the peer link of the global DC gateway.
```

## Examples

```bash
hcloud DC DeletePeerLink --cli-profile=profileName --project_id=value --global_dc_gateway_id=value --peer_link_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
