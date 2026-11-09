# UpdateSiteNetwork

This API is used to update a site network.

- Service: CC (CC)
- API Version: v3
- Request: `PUT /v3/{{domain_id}}/dcaas/site-networks/{{site_network_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --site_network_id
    required    string    path    Site network ID.
  --site_network.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --site_network.name
    optional    string    body    Instance name.
  --site_network.tags.[N].key
    optional    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --site_network.tags.[N].value
    optional    string    body    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC UpdateSiteNetwork/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC UpdateSiteNetwork/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "site_network": {
      "description": "description",
      "name": "name",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa",
    "site_network_id": "b3983675-4c10-46b0-b451-ab2280b025d5"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC UpdateSiteNetwork/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  site_network.id
    string    Instance ID.
  site_network.name
    string    Instance name.
  site_network.description
    string    Resource description. Angle brackets (<>) are not allowed.
  site_network.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  site_network.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  site_network.domain_id
    string    ID of the account that the instance belongs to.
  site_network.state
    string    Site network status.
    
    - **AVAILABLE**: The site network is available.
    - **UPDATING**: The site network is being updated.
    - **FAILED**: The site network failed.
    - **CREATING**: The site network is being created.
    - **DELETING**: The site network is being deleted.
    - **DELETED**: The site network is deleted.
    - **NON-COMPLETE**: The configuration is incomplete.
    - **RESTORING**: The site network is being restored.
  site_network.enterprise_project_id
    string    ID of the enterprise project that the resource belongs to.
  site_network.apply_policy_id
    string    Policy ID.
  site_network.tags.[N].key
    string    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  site_network.tags.[N].value
    string    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
  site_network.topology
    string    Site network topology.
    
    - **p2p**: point-to-point topology
    - **mesh**: mesh topology
    - **star**: star topology
    - **hybrid**: hybrid topology
  site_network.connections.[N]
    array<string>    Site-to-site connection.
  site_network.sites.[N]
    array<string>    Site information.
  site_network.hub_site.region_id
    string    Region ID.
  site_network.hub_site.project_id
    string    Project ID.
  site_network.hub_site.gateway_type
    string    Gateway type. **GDGW** indicates global DC gateways.
  site_network.hub_site.gateway_id
    string    Gateway ID.
  site_network.hub_site.site_code
    string    Site code.
  site_network.hub_site.asn
    integer    ASN of the network instance when BGP is used for routing.
  site_network.spoke_sites.[N]
    array<string>    Site information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "0050ea65af7e190d9a791d9e69f28e63",
  "site_network": {
    "apply_policy_id": "43ad756e-2780-463e-a8ed-27a5bd77b7a7",
    "connections": [
      {
        "bandwidth_size": 20,
        "cross_region_type": "inter-region",
        "edge_pair": [
          {
            "gateway_id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b1",
            "gateway_type": "GDGW",
            "id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
            "project_id": "XXX",
            "region_id": "region-abc",
            "site_code": "region-abc"
          },
          {
            "gateway_id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b1",
            "gateway_type": "GDGW",
            "id": "1c233723-234c-4b50-8fba-7072b4c6aa11",
            "project_id": "XXX",
            "region_id": "region-abc",
            "site_code": "region-abc"
          }
        ],
        "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
        "is_bind_bandwidth": false,
        "is_frozen": false,
        "state": "AVAILABLE"
      }
    ],
    "created_at": "2023-10-09T10:15:32.134Z",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "eb350a5c-06c1-4b12-9ae4-3820f31faaa0",
    "name": "er-connection",
    "sites": [
      {
        "gateway_id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
        "gateway_type": "GDGW",
        "project_id": "XXX",
        "region_id": "region-abc",
        "site_code": "region-abc"
      },
      {
        "gateway_id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b1",
        "gateway_type": "GDGW",
        "project_id": "XXX",
        "region_id": "region-abc",
        "site_code": "region-abc"
      }
    ],
    "state": "AVAILABLE",
    "topology": "p2p",
    "updated_at": "2023-10-09T10:15:32.134Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
