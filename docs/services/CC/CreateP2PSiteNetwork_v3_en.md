# CreateP2PSiteNetwork

This API is used to create a P2P site network.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/dcaas/p2p-site-networks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --p2p_site_network
    required    object    body    -
  --p2p_site_network.name
    required    string    body    Instance name.
  --p2p_site_network.sites.[N]
    required    object    body    Definition of the two ends of a site-to-site connection on a P2P site network. The length is fixed to an array of 2.
  --p2p_site_network.sites.[N].gateway_id
    required    string    body    Gateway ID.
  --p2p_site_network.sites.[N].gateway_type
    required    string    body    Gateway type. **GDGW** indicates global DC gateways.
  --p2p_site_network.sites.[N].project_id
    required    string    body    Project ID.
  --p2p_site_network.sites.[N].region_id
    required    string    body    Region ID.
  --p2p_site_network.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --p2p_site_network.enterprise_project_id
    optional    string    body    ID of the enterprise project that the resource belongs to.
  --p2p_site_network.tags.[N].key
    optional    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --p2p_site_network.tags.[N].value
    optional    string    body    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC CreateP2PSiteNetwork/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateP2PSiteNetwork/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "p2p_site_network": {
      "description": "value",
      "enterprise_project_id": "value",
      "name": "value",
      "sites": [
        {
          "gateway_id": "value",
          "gateway_type": "value",
          "project_id": "value",
          "region_id": "value"
        }
      ],
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC CreateP2PSiteNetwork/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
  "site_network": {
    "apply_policy_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "connections": [],
    "created_at": "2023-10-09T10:15:32.134Z",
    "description": "description",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "name": "name",
    "state": "CREATING",
    "topology": "p2p",
    "updated_at": "2023-10-09T10:15:32.134Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
