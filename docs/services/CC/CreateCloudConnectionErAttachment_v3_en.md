# CreateCloudConnectionErAttachment

This API is used to create an enterprise router attachment for a cloud connection.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/er-attachments`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --cloud_connection_id
    required    string    path    Cloud connection ID.
  --domain_id
    required    string    path    Account ID.
  --er_attachment.cloud_connection_region_id
    required    string    body    Region ID of the cloud connection.
  --er_attachment.cloud_connection_site_code
    required    string    body    Cloud connection site.
  --er_attachment.er_id
    required    string    body    Enterprise router ID.
  --er_attachment.er_project_id
    required    string    body    Project ID of the enterprise router.
  --er_attachment.er_region_id
    required    string    body    Region ID of the enterprise router.
  --er_attachment.er_site_code
    required    string    body    Enterprise router site code.
  --er_attachment.name
    required    string    body    Instance name.
  --er_attachment.bandwidth_size
    optional    integer    body    Bandwidth capacity, in Mbit/s.
  --er_attachment.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --er_attachment.er_route_table_id
    optional    string    body    ID of an enterprise router route table.
  --er_attachment.global_connection_bandwidth_id
    optional    string    body    Global connection bandwidth ID.
```

## Examples

1. Run `hcloud CC CreateCloudConnectionErAttachment/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateCloudConnectionErAttachment/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "er_attachment": {
      "bandwidth_size": 1,
      "cloud_connection_region_id": "value",
      "cloud_connection_site_code": "value",
      "description": "value",
      "er_id": "value",
      "er_project_id": "value",
      "er_region_id": "value",
      "er_route_table_id": "value",
      "er_site_code": "value",
      "global_connection_bandwidth_id": "value",
      "name": "value"
    }
  },
  "path": {
    "cloud_connection_id": "value",
    "domain_id": "value"
  }
}
```

```bash
hcloud CC CreateCloudConnectionErAttachment/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
