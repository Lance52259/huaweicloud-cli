# CreateCloudConnectionDcAttachment

This API is used to create a DC gateway attachment for a cloud connection.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/dc-attachments`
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
  --dc_attachment.cloud_connection_region_id
    required    string    body    Region ID of the cloud connection.
  --dc_attachment.cloud_connection_site_code
    required    string    body    Cloud connection site.
  --dc_attachment.dc_gateway_id
    required    string    body    ID of a DC gateway.
  --dc_attachment.dc_gateway_project_id
    required    string    body    Project ID of a DC gateway.
  --dc_attachment.dc_gateway_region_id
    required    string    body    Region ID.
  --dc_attachment.dc_gateway_site_code
    required    string    body    Site code.
  --dc_attachment.dc_gateway_type
    required    string    body    DC gateway type. **gdgw**: global DC gateway
  --dc_attachment.name
    required    string    body    Instance name.
  --dc_attachment.bandwidth_size
    optional    integer    body    Bandwidth capacity, in Mbit/s.
  --dc_attachment.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --dc_attachment.global_connection_bandwidth_id
    optional    string    body    Global connection bandwidth ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC CreateCloudConnectionDcAttachment/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateCloudConnectionDcAttachment/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dc_attachment": {
      "bandwidth_size": 20,
      "cloud_connection_region_id": "region-abc",
      "cloud_connection_site_code": "site-abc",
      "dc_gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "dc_gateway_project_id": "32f7402e18154ce5861c9989df956394",
      "dc_gateway_region_id": "region-abc",
      "dc_gateway_site_code": "site-abc",
      "dc_gateway_type": "gdgw",
      "description": "description",
      "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "name": "name"
    }
  },
  "path": {
    "cloud_connection_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC CreateCloudConnectionDcAttachment/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
