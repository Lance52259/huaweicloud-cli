# ListCentralNetworkPolicies

This API is used to query the list of central network policies.

Parameters **marker** and **limit** are used for pagination query. The default value of **limit** is **0**. If **marker** is not specified, the first data record is returned.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/policies`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --central_network_id
    required    string    path    Central network ID.
  --domain_id
    required    string    path    Account ID.
  --id.[N]
    optional    array<string>    query    Resource ID. Multiple IDs can be queried.
  --is_applied
    optional    boolean    query    Whether the policy is applied or not.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --sort_dir
    optional    string    query    Whether the resources are sorted in ascending or descending order. **asc** indicates the ascending order and **desc** indicates the descending order.
  --sort_key
    optional    string    query    Field for sorting.
  --state.[N]
    optional    array<string>    query    Policy status. Multiple statuses can be queried.
  --version.[N].version
    optional    integer    body    Version identifier.
```

## Examples

1. Run `hcloud CC ListCentralNetworkPolicies/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListCentralNetworkPolicies/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "version": [
      {
        "version": 1
      }
    ]
  },
  "path": {
    "central_network_id": "value",
    "domain_id": "value"
  },
  "query": {
    "id.[N]": [
      "value1"
    ],
    "is_applied": true,
    "limit": 1,
    "marker": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "state.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud CC ListCentralNetworkPolicies/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "central_network_policies": [
    {
      "central_network_id": "e096c86f-817c-418c-945c-6b1d8860a15d",
      "created_at": "2023-10-09T06:22:40.857Z",
      "document": {
        "default_plane": "default-plane",
        "er_instances": [
          {
            "enterprise_router_id": "395b0884-aab4-4bf0-8cb8-7f2da26708dd",
            "project_id": "XXX",
            "region_id": "region-abc"
          }
        ],
        "planes": [
          {
            "associate_er_tables": [
              {
                "enterprise_router_id": "395b0884-aab4-4bf0-8cb8-7f2da26708dd",
                "enterprise_router_table_id": "cc542128-5c2d-402a-8960-53bb2ed9484e",
                "project_id": "XXX",
                "region_id": "region-abc"
              }
            ],
            "name": "default-plane"
          }
        ]
      },
      "document_template_version": "2022.08.30",
      "domain_id": "XXX",
      "id": "f03478aa-3975-4ca7-9fb2-b49428a01636",
      "is_applied": true,
      "state": "AVAILABLE",
      "version": 1
    }
  ],
  "page_info": {
    "current_count": 1
  },
  "request_id": "76bfd2b0d492d0e479fbbd3981869c12"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
