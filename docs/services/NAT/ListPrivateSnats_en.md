# ListPrivateSnats

This API is used to query SNAT rules.

- Service: NAT (NAT)
- API Version: v2
- Request: `GET /v3/{{project_id}}/private-nat/snat-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cidr
    optional    array<string>    query    Specifies the CIDR block that matches the SNAT rule.
  --description
    optional    array<string>    query    Provides supplementary information about the SNAT rule.
  --enterprise_project_id
    optional    array<string>    query    Specifies the ID of the enterprise project that is associated with the SNAT rule when the SNAT rule is being created.
  --gateway_id
    optional    array<string>    query    Specifies the private NAT gateway ID.
  --id
    optional    array<string>    query    Specifies the SNAT rule ID.
  --limit
    optional    integer    query    Specifies the number of records displayed on each page.
    The value ranges from 1 to 2000.
    Default value: 2000
  --marker
    optional    string    query    Specifies the start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
    The value is obtained from next_marker or previous_marker in PageInfo queried last time.
  --page_reverse
    optional    boolean    query    Specifies whether to query resources on the previous page.
  --transit_ip_address
    optional    array<string>    query    Specifies the transit IP address.
  --transit_ip_id
    optional    array<string>    query    Specifies the ID of the transit IP address.
  --virsubnet_id
    optional    array<string>    query    Specifies the ID of the subnet that matches the SNAT rule.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT ListPrivateSnats --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT ListPrivateSnats --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cidr": [
      "value1"
    ],
    "description": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "gateway_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "transit_ip_address": [
      "value1"
    ],
    "transit_ip_id": [
      "value1"
    ],
    "virsubnet_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT ListPrivateSnats --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  snat_rules.[N].id
    string    Specifies the SNAT rule ID.
  snat_rules.[N].project_id
    string    Specifies the project ID.
  snat_rules.[N].gateway_id
    string    Specifies the private NAT gateway ID.
  snat_rules.[N].cidr
    string    Specifies the CIDR block that matches the SNAT rule.
    Constraints:
    - Either this parameter or virsubnet_id must be specified.
    - The CIDR block cannot be the same as that of an existing SNAT rule.
  snat_rules.[N].virsubnet_id
    string    Specifies the ID of the subnet that matches the SNAT rule.
    Constraint: Either this parameter or cidr must be specified.
  snat_rules.[N].description
    string    Provides supplementary information about the SNAT rule.
  snat_rules.[N].transit_ip_associations.[N].transit_ip_id
    string    Specifies the ID of the transit IP address.
  snat_rules.[N].transit_ip_associations.[N].transit_ip_address
    string    Specifies the transit IP address.
  snat_rules.[N].created_at
    string    Specifies when the SNAT rule was created. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  snat_rules.[N].updated_at
    string    Specifies when the SNAT rule was updated. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  snat_rules.[N].enterprise_project_id
    string    Specifies the enterprise project ID.
  snat_rules.[N].status
    string    Specifies the SNAT rule status of a private NAT gateway.
    The value can be:
    - ACTIVE: The SNAT rule is running properly.
    - FROZEN: The SNAT rule is frozen.
    - INACTIVE: The SNAT rule is inactive.
  page_info.next_marker
    string    Specifies the ID of the last record in this query, which can be used in the next query.
  page_info.previous_marker
    string    Specifies the ID of the first record in the pagination query result. When page_reverse is set to true, this parameter is used together to query resources on the previous page.
  page_info.current_count
    integer    Specifies the ID of the last record in the pagination query result. It is usually used to query resources on the next page.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "af4dbb83-7ca0-4ed1-b28b-668c1f9c6b81",
    "previous_marker": "8a522ff9-8158-494b-83cd-533b045700e6"
  },
  "request_id": "69806207-62e3-4950-b463-ff5c1779b714",
  "snat_rules": [
    {
      "cidr": "",
      "created_at": "2019-10-22T03:33:07",
      "description": "snat rule description",
      "gateway_id": "80da6f26-94eb-4537-97f0-5a56f4d04cfb",
      "id": "8a522ff9-8158-494b-83cd-533b045700e6",
      "project_id": "cfa563efb77d4b6d9960781d82530fd8",
      "status": "ACTIVE",
      "transit_ip_associations": [
        {
          "transit_ip_address": "172.20.1.98",
          "transit_ip_id": "bbe7c2e7-3bad-445b-a067-b30acce66053"
        }
      ],
      "updated_at": "2019-10-22T03:33:07",
      "virsubnet_id": "95df1b88-d9bc-4edd-a808-a771dd4ded32"
    },
    {
      "cidr": "",
      "created_at": "2019-10-22T03:31:19",
      "description": "snat rule description",
      "gateway_id": "80da6f26-94eb-4537-97f0-5a56f4d04cfb",
      "id": "af4dbb83-7ca0-4ed1-b28b-668c1f9c6b81",
      "project_id": "cfa563efb77d4b6d9960781d82530fd8",
      "status": "ACTIVE",
      "transit_ip_associations": [
        {
          "transit_ip_address": "172.20.1.10",
          "transit_ip_id": "36a3049a-1682-48b3-b1cf-cb986a3350ef"
        }
      ],
      "updated_at": "2019-10-22T03:31:19",
      "virsubnet_id": "5b9ea497-727d-4ad0-a99e-3984b3f5aaed"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
