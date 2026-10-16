# ListEnterpriseRouters

This API is used to query enterprise routers.

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-router/instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id.[N]
    optional    array<string>    query    Enterprise project ID
  --id.[N]
    optional    array<string>    query    Query by resource ID. Multiple resources can be queried at a time.
  --limit
    optional    integer    query    Number of records on each page.
    Value range: 0 to 2000
  --marker
    optional    string    query    ID of the last enterprise router on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with limit.
  --owned_by_self
    optional    boolean    query    Filter whether the resource belongs to the current tenant; when the value is true, only check the resources belonging to the current tenant, excluding shared resources; when it is false, check the current tenant and the resources shared to the tenant;
  --resource_id.[N]
    optional    array<string>    query    Attachment resource IDs
  --sort_dir.[N]
    optional    array<string>    query    Sorting order, including **asc** (ascending order) and **desc** (descending order). The default value is **asc**.
  --sort_key.[N]
    optional    array<string>    query    Sort by ID, name, or state. By default, ID is used.
  --state.[N]
    optional    array<string>    query    Enterprise router status
```

## Examples

1. Run `hcloud ER ListEnterpriseRouters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER ListEnterpriseRouters --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "owned_by_self": true,
    "resource_id.[N]": [
      "value1"
    ],
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ],
    "state.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud ER ListEnterpriseRouters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "asn": 64512,
      "auto_accept_shared_attachments": false,
      "availability_zone_ids": [
        "az1",
        "az2"
      ],
      "created_at": "2019-09-06 02:11:13Z",
      "default_association_route_table_id": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
      "default_propagation_route_table_id": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
      "description": "this is my first enterprise router",
      "enable_default_association": true,
      "enable_default_propagation": true,
      "enterprise_project_id": 0,
      "id": "94c2b814-99dc-939a-e811-ae84c61ea3ff",
      "name": "my_er",
      "project_id": "08d5a9564a704afda6039ae2babbef3c",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "updated_at": "2019-09-06 02:11:13Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "2"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
