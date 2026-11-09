# CreateCloudConnection

This API is used to create a cloud connection.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/cloud-connections`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --cloud_connection.name
    required    string    body    Instance name.
  --cloud_connection.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --cloud_connection.enterprise_project_id
    optional    string    body    ID of the enterprise project that the resource belongs to.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC CreateCloudConnection/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateCloudConnection/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_connection": {
      "description": "description",
      "enterprise_project_id": "0c478f9e-73a4-4c45-b9bc-b2c3bfc0d4c0",
      "name": "name"
    }
  },
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC CreateCloudConnection/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "cloud_connection": {
    "admin_state_up": true,
    "bandwidth_package_number": 0,
    "created_at": "2023-09-20T08:28:28Z",
    "description": "cloud-connection description",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "XXX",
    "inter_region_bandwidth_number": 0,
    "name": "cloud-connection name",
    "network_instance_number": 0,
    "status": "ACTIVE",
    "tags": [],
    "updated_at": "2023-09-20T08:28:28Z",
    "used_scene": "vpc"
  },
  "request_id": "d793a71f70e9370278b046ae39338393"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
