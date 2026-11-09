# CreateSiteNetworkPolicy

This API is used to add a read-only site network policy. A policy cannot be modified. If the policy cannot meet your requirements, you need to add a new policy.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/dcaas/site-network/{{site_network_id}}/policies`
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
  --site_network_policy.created_at
    required    string    body    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  --site_network_policy.domain_id
    required    string    body    ID of the account that the instance belongs to.
  --site_network_policy.id
    required    string    body    Instance ID.
  --site_network_policy.name
    required    string    body    Instance name.
  --site_network_policy.topology
    required    string    body    Site network topology.
    
    - **p2p**: point-to-point topology
    - **mesh**: mesh topology
    - **star**: star topology
    - **hybrid**: hybrid topology
  --site_network_policy.updated_at
    required    string    body    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  --site_network_policy.version
    required    integer    body    Version identifier.
  --site_network_policy.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC CreateSiteNetworkPolicy/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateSiteNetworkPolicy/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "site_network_policy": {
      "created_at": "string",
      "description": "description",
      "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
      "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "name": "name",
      "topology": "mesh",
      "updated_at": "string",
      "version": 1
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
hcloud CC CreateSiteNetworkPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Request ID.
  site_network_policy.id
    string    Instance ID.
  site_network_policy.name
    string    Instance name.
  site_network_policy.description
    string    Resource description. Angle brackets (<>) are not allowed.
  site_network_policy.version
    integer    Version identifier.
  site_network_policy.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  site_network_policy.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  site_network_policy.domain_id
    string    ID of the account that the instance belongs to.
  site_network_policy.topology
    string    Site network topology.
    
    - **p2p**: point-to-point topology
    - **mesh**: mesh topology
    - **star**: star topology
    - **hybrid**: hybrid topology
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "site_network_policy": {}
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
