# ListSiteNetworkPolicyChangeSet

This API is used query the changes between the current policy and applied policy.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/dcaas/site-network/{{site_network_id}}/policies/{{policy_id}}/change-set`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
hcloud CC ListSiteNetworkPolicyChangeSet/v3 --cli-profile=profileName --domain_id=value --policy_id=value --site_network_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  site_network_policy_change_set
    string    -
  site_network_policy_change_set.operation_id
    string    Operation type.
    
    - **AddSiteNetworkSite**: Add a site.
    - **RemoveSiteNetworkSite**: Delete a site.
    - **AddSiteConnection**: Add a site-to-site connection.
    - **RemoveSiteConnection**: Delete a site-to-site connection.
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
  "site_network_policy_change_set": [
    {
      "operation_id": "AddSiteNetworkSite"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
