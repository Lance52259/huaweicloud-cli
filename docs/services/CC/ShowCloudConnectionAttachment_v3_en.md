# ShowCloudConnectionAttachment

This API is used to query the details of a cloud connection attachment.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/attachments/{{id}}`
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
hcloud CC ShowCloudConnectionAttachment/v3 --cli-profile=profileName --cloud_connection_id=value --domain_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  attachment.id
    string    Instance ID.
  attachment.name
    string    Instance name.
  attachment.description
    string    Resource description. Angle brackets (<>) are not allowed.
  attachment.domain_id
    string    ID of the account that the instance belongs to.
  attachment.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  attachment.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  attachment.cloud_connection_id
    string    Cloud connection ID.
  attachment.cloud_connection_region_id
    string    Region ID of the cloud connection.
  attachment.cloud_connection_site_code
    string    Cloud connection site.
  attachment.attachment_instance_id
    string    Peer instance ID of the cloud connection attachment.
  attachment.attachment_instance_type
    string    Type of resources that can be added to a cloud connection as attachments.
    - **vpc**: VPC
    - **vpn**: VPN
    - **dc_gateway**: DC gateway
  attachment.attachment_instance_sub_resource_id
    string    Sub-resource ID of the peer instance of the cloud connection attachment.
  attachment.attachment_instance_project_id
    string    Project ID used by the peer instance of the cloud connection attachment.
  attachment.attachment_instance_region_id
    string    ID of the region where the peer instance of the cloud connection attachment is created.
  attachment.attachment_instance_site_code
    string    Site code of the peer instance of the cloud connection attachment.
  attachment.state
    string    Cloud connection attachment status.
    - **AVAILABLE**
    - **CREATING**
    - **UPDATING**
    - **DELETING**
    - **FAILED**
    - **DELETED**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attachment": {
    "attachment_instance_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "attachment_instance_project_id": "32f7402e18154ce5861c9989df956394",
    "attachment_instance_region_id": "cn-north-4",
    "attachment_instance_site_code": "cn-north-4",
    "attachment_instance_type": "vpc",
    "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "cloud_connection_region_id": "cn-north-4",
    "cloud_connection_site_code": "cn-north-4",
    "created_at": "2024-06-05T07:08:09.479Z",
    "description": "description",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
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
