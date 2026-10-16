# CreateSiteNetworkPolicy

This API is used to add a read-only site network policy. A policy cannot be modified. If the policy cannot meet your requirements, you need to add a new policy.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/dcaas/site-network/{{site_network_id}}/policies`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --site_network_id
    required    string    path    Site network ID.
  --site_network_policy
    required    object    body    -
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

1. Run `hcloud CC CreateSiteNetworkPolicy/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateSiteNetworkPolicy/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "site_network_policy": {
      "created_at": "value",
      "description": "value",
      "domain_id": "value",
      "id": "value",
      "name": "value",
      "topology": "value",
      "updated_at": "value",
      "version": 1
    }
  },
  "path": {
    "domain_id": "value",
    "site_network_id": "value"
  }
}
```

```bash
hcloud CC CreateSiteNetworkPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Request ID.
  site_network_policy
    string    -
  site_network_policy.id
    string    -
  site_network_policy.name
    string    -
  site_network_policy.description
    string    Resource description. Angle brackets (<>) are not allowed.
  site_network_policy.version
    string    -
  site_network_policy.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  site_network_policy.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  site_network_policy.domain_id
    string    -
  site_network_policy.topology
    string    -
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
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
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
