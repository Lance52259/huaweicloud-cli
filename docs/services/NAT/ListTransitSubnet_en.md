# ListTransitSubnet

Querying Transit Subnets.

- Service: NAT (NAT)
- API Version: v2
- Request: `GET /v3/{{project_id}}/private-nat/transit-subnets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    array<string>    query    Provides supplementary information about the transit subnet.
  --id
    optional    array<string>    query    Specifies the transit subnet ID.
  --limit
    optional    integer    query    Specifies the number of records returned on each page. Value range: 1–2000 Default value: 2000
  --marker
    optional    string    query    Specifies the start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.  The value was obtained from next_marker or previous_marker in PageInfo queried last time.
  --name
    optional    array<string>    query    Specifies the transit subnet name.
  --page_reverse
    optional    boolean    query    Specifies whether to query the previous page.
  --status
    optional    array<string>    query    Status of the transit subnet. The value can be active or inactive. Specify either status or description.
  --virsubnet_id
    optional    array<string>    query    Specifies the subnet ID of the current tenant.
  --virsubnet_project_id
    optional    array<string>    query    Specifies the ID of the project to which the transit subnet belongs.
  --vpc_id
    optional    array<string>    query    Specifies the ID of the VPC to which the transit subnet belongs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT ListTransitSubnet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT ListTransitSubnet --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "page_reverse": true,
    "status": [
      "value1"
    ],
    "virsubnet_id": [
      "value1"
    ],
    "virsubnet_project_id": [
      "value1"
    ],
    "vpc_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT ListTransitSubnet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  transit_subnets.[N].id
    string    Specifies the transit subnet ID.
  transit_subnets.[N].name
    string    Specifies the transit subnet name.
  transit_subnets.[N].description
    string    Provides supplementary information about the transit subnet.
  transit_subnets.[N].virsubnet_project_id
    string    Specifies the ID of the project to which the transit subnet belongs.
  transit_subnets.[N].project_id
    string    Specifies the project ID.
  transit_subnets.[N].vpc_id
    string    Specifies the ID of the VPC to which the transit subnet belongs.
  transit_subnets.[N].virsubnet_id
    string    Specifies the transit subnet ID.
  transit_subnets.[N].cidr
    string    Specifies the CIDR block of the transit subnet.
  transit_subnets.[N].type
    string    Specifies the transit subnet type. The value can only be VPC.
  transit_subnets.[N].status
    string    Status of the transit subnet. The value can be active or inactive. Specify either status or description.
  transit_subnets.[N].ip_count
    integer    Specifies the number of IP addresses that has been assigned from the transit subnet.
  transit_subnets.[N].created_at
    string    Specifies when the transit subnet was assigned. It is a UTC time in yyyy-mm-ddThh:mm:ssZ format.
  transit_subnets.[N].updated_at
    string    Specifies when the transit subnet was updated. It is a UTC time in yyyy-mm-ddThh:mm:ssZ format.
  transit_subnets.[N].tags.[N].key
    string    Specifies any tag that is not included. Each tag can contain a maximum of 10 keys, and each key can contain a maximum of 10 values. The structure body cannot be missing, and the key cannot be left blank or set to an empty string. Keys must be unique and values of a key must be unique. Resources not identified by different keys are in OR relationship, and values in one tag are in OR relationship. If no filtering condition is specified, full data is returned.
  transit_subnets.[N].tags.[N].value
    string    Specifies the request ID.
  request_id
    string    Specifies the request ID.
  page_info.next_marker
    string    Specifies the ID of the last record in this query, which can be used in the next query.
  page_info.previous_marker
    string    Specifies the ID of the first record in the pagination query result. When page_reverse is set to true, this parameter is used together to query resources on the previous page.
  page_info.current_count
    integer    Specifies the ID of the last record in the pagination query result. It is usually used to query resources on the next page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "previous_marker": "14338426-6afe-4019-996b-018008113013"
  },
  "request_id": "a7b00469-5a31-4274-bb10-59167243383e",
  "transit_subnets": [
    {
      "cidr": "192.168.1.0/24",
      "created_at": "2021-07-01T09:15:54Z",
      "description": "transit-subnet-description",
      "id": "48b55781-306c-4a90-9cc0-d376337fae4f",
      "ip_count": 0,
      "name": "transit-subnet_t1",
      "project_id": "aea5011c0bc2454d8645a560345da810",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "type": "VPC",
      "updated_at": "2021-04-01T09:15:54Z",
      "virsubnet_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
      "virsubnet_project_id": "aea5011c0bc2454d8645a560345da810",
      "vpc_id": "f9169a4f-5f0a-41ce-b2a3-834c15b038c2"
    },
    {
      "cidr": "192.168.2.0/24",
      "created_at": "2021-07-01T09:15:54Z",
      "description": "transit-subnet-description",
      "id": "500caad8-5023-11f0-8369-02421d92b15b",
      "ip_count": 0,
      "name": "transit-subnet_t2",
      "project_id": "aea5011c0bc2454d8645a560345da810",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key2",
          "value": "value2"
        }
      ],
      "type": "VPC",
      "updated_at": "2021-04-01T09:15:54Z",
      "virsubnet_id": "2759da7b-8015-404c-ae0a-a389007b0e2d",
      "virsubnet_project_id": "aea5011c0bc2454d8645a560345da810",
      "vpc_id": "f9169a4f-5f0a-41ce-b2a3-834c15b038c2"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
