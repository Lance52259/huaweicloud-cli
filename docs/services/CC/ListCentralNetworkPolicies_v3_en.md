# ListCentralNetworkPolicies

This API is used to query the list of central network policies.

Parameters **marker** and **limit** are used for pagination query. The default value of **limit** is **0**. If **marker** is not specified, the first data record is returned.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/policies`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --central_network_id
    required    string    path    Central network ID.
  --domain_id
    required    string    path    Account ID.
  --id
    optional    array    query    Resource ID. Multiple IDs can be queried.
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
  --state
    optional    array    query    Policy status. Multiple statuses can be queried.
  --version
    optional    array    query    The version used for query. Multiple versions can be specified for query.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListCentralNetworkPolicies/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListCentralNetworkPolicies/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "central_network_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "id": [
      "b30ce6ac-bc8f-02d3-6b43-175b950b0fc3"
    ],
    "is_applied": [
      true
    ],
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "sort_dir": "asc",
    "sort_key": "id",
    "state": [
      "available"
    ],
    "version": [
      1
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListCentralNetworkPolicies/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  page_info.next_marker
    string    Backward pagination identifier.
  page_info.previous_marker
    string    Forward pagination identifier.
  page_info.current_count
    integer    Number of the resources in the current list.
  central_network_policies.[N]
    array<string>    Details of the central network policy.
```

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
