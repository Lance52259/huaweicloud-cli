# DisassociateCloudConnectionErAttachmentBandwidth

This API is used to unbind the bandwidth from an enterprise router attachment on a cloud connection.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/er-attachments/{{id}}/disassociate`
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
hcloud CC DisassociateCloudConnectionErAttachmentBandwidth/v3 --cli-profile=profileName --cloud_connection_id=value --domain_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  request_id
    string    Request ID.
  er_attachment.id
    string    Instance ID.
  er_attachment.name
    string    Instance name.
  er_attachment.description
    string    Resource description. Angle brackets (<>) are not allowed.
  er_attachment.domain_id
    string    ID of the account that the instance belongs to.
  er_attachment.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  er_attachment.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  er_attachment.cloud_connection_id
    string    Cloud connection ID.
  er_attachment.cloud_connection_region_id
    string    Region ID of the cloud connection.
  er_attachment.cloud_connection_site_code
    string    Cloud connection site.
  er_attachment.er_id
    string    Enterprise router ID.
  er_attachment.er_route_table_id
    string    ID of an enterprise router route table.
  er_attachment.er_project_id
    string    Project ID of the enterprise router.
  er_attachment.er_region_id
    string    Region ID of the enterprise router.
  er_attachment.er_site_code
    string    Enterprise router site code.
  er_attachment.er_attachment_id
    string    Enterprise router attachment ID.
  er_attachment.global_connection_bandwidth_id
    string    Global connection bandwidth ID.
  er_attachment.bandwidth_size
    integer    Bandwidth capacity, in Mbit/s.
  er_attachment.state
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
  "er_attachment": {
    "bandwidth_size": 20,
    "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "cloud_connection_region_id": "cn-north-4",
    "cloud_connection_site_code": "cn-north-4",
    "created_at": "2024-06-05T07:08:09.479Z",
    "description": "description",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "er_attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "er_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "er_project_id": "32f7402e18154ce5861c9989df956394",
    "er_region_id": "cn-north-4",
    "er_route_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "er_site_code": "cn-north-bj4",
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
