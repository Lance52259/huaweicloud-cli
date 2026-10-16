# ListSiteNetworkPolicies

This API is used to query the list of site network policies.

Parameters **marker** and **limit** are used for pagination query. The default value of **limit** is **0**. If **marker** is not specified, the first data record is returned.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/dcaas/site-network/{{site_network_id}}/policies`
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
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --sort_dir
    optional    string    query    Whether the resources are sorted in ascending or descending order. **asc** indicates the ascending order and **desc** indicates the descending order.
  --sort_key
    optional    string    query    Field for sorting.
```

## Examples

1. Run `hcloud CC ListSiteNetworkPolicies/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListSiteNetworkPolicies/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "domain_id": "value",
    "site_network_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud CC ListSiteNetworkPolicies/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  site_network_policies
    array    List of site network policies.
  site_network_policies.id
    string    -
  site_network_policies.name
    string    -
  site_network_policies.description
    string    Resource description. Angle brackets (<>) are not allowed.
  site_network_policies.version
    string    -
  site_network_policies.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  site_network_policies.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  site_network_policies.domain_id
    string    -
  site_network_policies.topology
    string    -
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
  "site_network_policies": [
    {
      "created_at": "string",
      "description": "description",
      "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
      "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "name": "name",
      "topology": "mesh",
      "updated_at": "string",
      "version": 1
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
