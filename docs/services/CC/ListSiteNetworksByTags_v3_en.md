# ListSiteNetworksByTags

This API is used to query site networks by tag.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/dcaas/site-networks/filter`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --tags.[N].key
    required    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --tags.[N].values.[N]
    required    array<string>    body    List of values with the same key.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListSiteNetworksByTags/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListSiteNetworksByTags/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListSiteNetworksByTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  page_info
    string    -
  page_info.next_marker
    string    Backward pagination identifier.
  page_info.previous_marker
    string    Forward pagination identifier.
  page_info.current_count
    integer    Number of the resources in the current list.
  site_networks
    array    Site network list.
  site_networks.id
    string    -
  site_networks.name
    string    -
  site_networks.description
    string    Resource description. Angle brackets (<>) are not allowed.
  site_networks.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  site_networks.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  site_networks.domain_id
    string    -
  site_networks.state
    string    -
  site_networks.enterprise_project_id
    string    ID of the enterprise project that the resource belongs to.
  site_networks.apply_policy_id
    string    Policy ID.
  site_networks.tags
    array    Resource tags.
  site_networks.tags.key
    string    -
  site_networks.tags.value
    string    -
  site_networks.topology
    string    -
  site_networks.connections
    array    List of site-to-site connections.
  site_networks.connections.id
    string    -
  site_networks.connections.site_network_id
    string    Site network ID.
  site_networks.connections.state
    string    -
  site_networks.connections.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  site_networks.connections.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  site_networks.connections.edge_pair
    array    Definition of the two ends of a site-to-site connection. The length is fixed to an array of 2.
  site_networks.connections.edge_pair.id
    string    -
  site_networks.connections.edge_pair.region_id
    string    -
  site_networks.connections.edge_pair.gateway_id
    string    Gateway ID.
  site_networks.connections.edge_pair.gateway_type
    string    -
  site_networks.connections.edge_pair.site_code
    string    -
  site_networks.connections.edge_pair.project_id
    string    -
  site_networks.connections.cross_region_type
    string    -
  site_networks.connections.global_connection_bandwidth_id
    string    Global connection bandwidth ID.
  site_networks.connections.bandwidth_size
    string    -
  site_networks.connections.is_frozen
    boolean    Whether the resource is frozen.
  site_networks.connections.frozen_effect
    string    -
  site_networks.connections.is_bind_bandwidth
    boolean    Whether a bandwidth package is bound.
  site_networks.hub_site
    string    -
  site_networks.hub_site.region_id
    string    -
  site_networks.hub_site.project_id
    string    -
  site_networks.hub_site.gateway_type
    string    -
  site_networks.hub_site.gateway_id
    string    Gateway ID.
  site_networks.hub_site.site_code
    string    -
  site_networks.hub_site.asn
    integer    ASN of the network instance when BGP is used for routing.
  site_networks.sites
    array    A node in a point-to-point or mesh topology.
  site_networks.sites.region_id
    string    -
  site_networks.sites.project_id
    string    -
  site_networks.sites.gateway_type
    string    -
  site_networks.sites.gateway_id
    string    Gateway ID.
  site_networks.sites.site_code
    string    -
  site_networks.sites.asn
    integer    ASN of the network instance when BGP is used for routing.
  site_networks.spoke_sites
    string    -
  site_networks.spoke_sites.region_id
    string    -
  site_networks.spoke_sites.project_id
    string    -
  site_networks.spoke_sites.gateway_type
    string    -
  site_networks.spoke_sites.gateway_id
    string    Gateway ID.
  site_networks.spoke_sites.site_code
    string    -
  site_networks.spoke_sites.asn
    integer    ASN of the network instance when BGP is used for routing.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "8EDF12u71N...",
    "previous_marker": "8EDF12u71N..."
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
  "site_networks": [
    {
      "apply_policy_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "connections": [
        {
          "bandwidth_size": 20,
          "created_at": "string",
          "cross_region_type": "intra-region",
          "edge_pair": [
            {
              "gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
              "gateway_type": "GDGW",
              "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
              "project_id": "32f7402e18154ce5861c9989df956394",
              "region_id": "region-abc",
              "site_code": "site-abc"
            }
          ],
          "frozen_effect": "RELEASABLE",
          "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
          "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
          "is_bind_bandwidth": false,
          "is_frozen": false,
          "site_network_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
          "state": "AVAILABLE",
          "updated_at": "string"
        }
      ],
      "created_at": "string",
      "description": "description",
      "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
      "enterprise_project_id": "0c478f9e-73a4-4c45-b9bc-b2c3bfc0d4c0",
      "hub_site": {
        "asn": 64512,
        "gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "gateway_type": "GDGW",
        "project_id": "32f7402e18154ce5861c9989df956394",
        "region_id": "region-abc",
        "site_code": "site-abc"
      },
      "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "name": "name",
      "sites": [
        {
          "asn": 64512,
          "gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
          "gateway_type": "GDGW",
          "project_id": "32f7402e18154ce5861c9989df956394",
          "region_id": "region-abc",
          "site_code": "site-abc"
        }
      ],
      "spoke_sites": [
        {
          "asn": 64512,
          "gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
          "gateway_type": "GDGW",
          "project_id": "32f7402e18154ce5861c9989df956394",
          "region_id": "region-abc",
          "site_code": "site-abc"
        }
      ],
      "state": "AVAILABLE",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "topology": "mesh",
      "updated_at": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
