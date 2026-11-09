# ShowCloudConnection

This API is used to query the details about a cloud connection.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/cloud-connections/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud CC ShowCloudConnection/v3 --cli-profile=profileName --domain_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  cloud_connection.id
    string    Instance ID.
  cloud_connection.name
    string    Instance name.
  cloud_connection.description
    string    Resource description. Angle brackets (<>) are not allowed.
  cloud_connection.domain_id
    string    ID of the account that the instance belongs to.
  cloud_connection.enterprise_project_id
    string    ID of the enterprise project that the resource belongs to.
  cloud_connection.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  cloud_connection.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  cloud_connection.tags.[N].key
    string    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  cloud_connection.tags.[N].value
    string    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
  cloud_connection.status
    string    Cloud connection status.
    
    **ACTIVE**: The cloud connection is available.
  cloud_connection.sites.[N]
    array<string>    Site list.
  cloud_connection.site_peerings.[N]
    array<string>    Peer links of a site.
  cloud_connection.admin_state_up
    boolean    Administrative status of the cloud connection.
  cloud_connection.used_scene
    string    Application scenarios of a cloud connection.
    
    **VPC**: Each cloud connection is used to connect VPCs.
  cloud_connection.network_instance_number
    integer    Number of the network instances loaded to the cloud connection.
  cloud_connection.bandwidth_package_number
    integer    Number of the bandwidth packages bound to the cloud connection.
  cloud_connection.inter_region_bandwidth_number
    integer    Number of the inter-region bandwidths configured for the cloud connection.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cloud_connection": {
    "admin_state_up": true,
    "bandwidth_package_number": 0,
    "created_at": "2023-09-20T08:28:28Z",
    "description": "cloud-connection-description",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "XXX",
    "inter_region_bandwidth_number": 0,
    "name": "cloud-connection-name",
    "network_instance_number": 0,
    "status": "ACTIVE",
    "tags": [],
    "updated_at": "2023-09-20T08:28:28Z",
    "used_scene": "vpc"
  },
  "request_id": "c4a34234aa46915cb04531216c1cc379"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
