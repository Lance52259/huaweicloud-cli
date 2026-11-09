# ApplySiteNetworkPolicy

This API is used to apply a site network policy.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/dcaas/site-network/{{site_network_id}}/policies/{{policy_id}}/apply`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --policy_id
    required    string    path    Central network policy ID.
  --site_network_id
    required    string    path    Site network ID.
```

## Examples

```bash
hcloud CC ApplySiteNetworkPolicy/v3 --cli-profile=profileName --domain_id=value --policy_id=value --site_network_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  request_id
    string    Request ID.
  central_network_policy.id
    string    Instance ID.
  central_network_policy.name
    string    Instance name.
  central_network_policy.description
    string    Resource description. Angle brackets (<>) are not allowed.
  central_network_policy.version
    integer    Version identifier.
  central_network_policy.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  central_network_policy.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  central_network_policy.domain_id
    string    ID of the account that the instance belongs to.
  central_network_policy.topology
    string    Site network topology.
    
    - **p2p**: point-to-point topology
    - **mesh**: mesh topology
    - **star**: star topology
    - **hybrid**: hybrid topology
  central_network_policy_change_set.[N].operation_id
    string    Operation type.
    
    - **AddSiteNetworkSite**: Add a site.
    - **RemoveSiteNetworkSite**: Delete a site.
    - **AddSiteConnection**: Add a site-to-site connection.
    - **RemoveSiteConnection**: Delete a site-to-site connection.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "central_network_policy": {},
  "central_network_policy_change_set": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
