# DisassociateCloudConnectionDcAttachmentBandwidth

This API is used to unbind the bandwidth from a DC gateway attachment on a cloud connection.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/dc-attachments/{{id}}/disassociate`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --cloud_connection_id
    required    string    path    Cloud connection ID.
  --domain_id
    required    string    path    Account ID.
  --id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud CC DisassociateCloudConnectionDcAttachmentBandwidth/v3 --cli-profile=profileName --cloud_connection_id=value --domain_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  request_id
    string    Request ID.
  dc_attachment.id
    string    Instance ID.
  dc_attachment.name
    string    Instance name.
  dc_attachment.description
    string    Resource description. Angle brackets (<>) are not allowed.
  dc_attachment.domain_id
    string    ID of the account that the instance belongs to.
  dc_attachment.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  dc_attachment.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  dc_attachment.cloud_connection_id
    string    Cloud connection ID.
  dc_attachment.cloud_connection_region_id
    string    Region ID of the cloud connection.
  dc_attachment.cloud_connection_site_code
    string    Cloud connection site.
  dc_attachment.dc_gateway_id
    string    ID of a DC gateway.
  dc_attachment.dc_gateway_type
    string    DC gateway type. **gdgw**: global DC gateway
  dc_attachment.dc_gateway_project_id
    string    Project ID of a DC gateway.
  dc_attachment.dc_gateway_region_id
    string    Region ID.
  dc_attachment.dc_gateway_site_code
    string    Site code.
  dc_attachment.dc_gateway_peer_link_id
    string    Attachment ID of a DC gateway.
  dc_attachment.global_connection_bandwidth_id
    string    Global connection bandwidth ID.
  dc_attachment.bandwidth_size
    integer    Bandwidth capacity, in Mbit/s.
  dc_attachment.state
    string    Cloud connection attachment status.
    - **AVAILABLE**
    - **CREATING**
    - **UPDATING**
    - **DELETING**
    - **FAILED**
    - **DELETED**
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "dc_attachment": {
    "bandwidth_size": 20,
    "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "cloud_connection_region_id": "cn-north-4",
    "cloud_connection_site_code": "cn-north-4",
    "created_at": "2024-06-05T07:08:09.479Z",
    "dc_gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "dc_gateway_peer_link_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "dc_gateway_project_id": "32f7402e18154ce5861c9989df956394",
    "dc_gateway_region_id": "cn-north-4",
    "dc_gateway_site_code": "cn-north-bj4",
    "dc_gateway_type": "gdgw",
    "description": "description",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "global_connection_bandwidth_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "name": "name",
    "state": "AVAILABLE",
    "updated_at": "2024-06-05T07:08:09.479Z"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
