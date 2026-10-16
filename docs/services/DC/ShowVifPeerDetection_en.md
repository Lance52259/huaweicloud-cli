# ShowVifPeerDetection

This API is used to query the details about a connectivity detection task of a virtual interface peer, including the task ID, start time, end time, status, and packet loss rate.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/vif-peer-detections/{{vif_peer_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vif_peer_id
    required    string    path    Specifies the virtual interface peer ID.
```

## Examples

```bash
hcloud DC ShowVifPeerDetection --cli-profile=profileName --project_id=value --vif_peer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  vif_peer_detection
    string    -
  vif_peer_detection.domain_id
    string    Specifies the account ID.
  vif_peer_detection.end_time
    string    Specifies when the detection was ended.
  vif_peer_detection.id
    string    Specifies the ID of the connectivity detection task for the virtual interface peer.
  vif_peer_detection.loss_ratio
    integer    Specifies the packet loss rate.
  vif_peer_detection.project_id
    string    Specifies the tenant ID.
  vif_peer_detection.start_time
    string    Specifies when the detection was started.
  vif_peer_detection.status
    string    Specifies the detection status. The value can be:
    - **processing**: The detection is in progress.
    - **complete**: The detection is complete.
    - **error**: The detection exits unexpectedly.
  vif_peer_detection.vif_peer_id
    string    Specifies the ID of the virtual interface peer.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "string",
  "vif_peer_detection": {
    "domain_id": "221d3417d0a74b2dbac5611818e23456",
    "end_time": "2025-07-05 15:15:14",
    "id": "dc3ddc64-3305-4334-b0dc-7943d0789660",
    "loss_ratio": 0,
    "project_id": "221d3417d0a74b2dbac5611818e23456",
    "start_time": "2025-07-05 15:11:14",
    "status": "processing",
    "vif_peer_id": "5a7abd33-7b9e-4c70-b721-ceb05ded5465"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
