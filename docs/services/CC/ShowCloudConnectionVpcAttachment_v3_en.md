# ShowCloudConnectionVpcAttachment

This API is used to query the details of a VPC attachment on a cloud connection.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/vpc-attachments/{{id}}`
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
hcloud CC ShowCloudConnectionVpcAttachment/v3 --cli-profile=profileName --cloud_connection_id=value --domain_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  vpc_attachment.id
    string    Instance ID.
  vpc_attachment.name
    string    Instance name.
  vpc_attachment.description
    string    Resource description. Angle brackets (<>) are not allowed.
  vpc_attachment.domain_id
    string    ID of the account that the instance belongs to.
  vpc_attachment.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  vpc_attachment.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  vpc_attachment.cloud_connection_id
    string    Cloud connection ID.
  vpc_attachment.cloud_connection_region_id
    string    Region ID of the cloud connection.
  vpc_attachment.cloud_connection_site_code
    string    Cloud connection site.
  vpc_attachment.vpc_id
    string    VPC ID.
  vpc_attachment.vpc_project_id
    string    Project ID of the VPC.
  vpc_attachment.vpc_virsubnet_id
    string    VPC subnet ID.
  vpc_attachment.state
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
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
  "vpc_attachment": {
    "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "cloud_connection_region_id": "cn-north-4",
    "cloud_connection_site_code": "cn-north-4",
    "created_at": "2024-06-05T07:08:09.479Z",
    "description": "description",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "name": "name",
    "state": "AVAILABLE",
    "updated_at": "2024-06-05T07:08:09.479Z",
    "vpc_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "vpc_project_id": "32f7402e18154ce5861c9989df956394",
    "vpc_virsubnet_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
