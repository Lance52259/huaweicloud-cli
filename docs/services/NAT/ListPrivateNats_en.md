# ListPrivateNats

This API is used to query private NAT gateways.

- Service: NAT (NAT)
- API Version: v2
- Request: `GET /v3/{{project_id}}/private-nat/gateways`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    array<string>    query    Provides supplementary information about the private NAT gateway.
  --enterprise_project_id
    optional    array<string>    query    Specifies the ID of the enterprise project that is associated with the private NAT gateway when the private NAT gateway is created.
  --id
    optional    array<string>    query    Specifies the private NAT gateway ID.
  --limit
    optional    integer    query    Specifies the number of records displayed on each page.
    The value ranges from 1 to 2000.
    Default value: 2000
  --marker
    optional    string    query    Specifies the start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
    The value is obtained from next_marker or previous_marker in PageInfo queried last time.
  --name
    optional    array<string>    query    Specifies the private NAT gateway name.
  --page_reverse
    optional    boolean    query    Specifies whether to query resources on the previous page.
  --spec
    optional    array<string>    query    Specifies the private NAT gateway specifications.
    The value can be:
    - Small: small
    - Medium: medium
    - Large: large
    - Extra-large: extra-large
    - Extra-xlarge: enterprise NAT gateway
  --status
    optional    array<string>    query    Specifies the private NAT gateway status.
    The value can be:
    - ACTIVE: The private NAT gateway is running properly.
    - FROZEN: The private NAT gateway is frozen.
    - INACTIVE: The private NAT gateway is inactive.
  --virsubnet_id
    optional    array<string>    query    Specifies the ID of the subnet where the private NAT gateway resides.
  --vpc_id
    optional    array<string>    query    Specifies the ID of the VPC where the private NAT gateway resides.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT ListPrivateNats --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT ListPrivateNats --skeleton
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
    "enterprise_project_id": [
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
    "spec": [
      "value1"
    ],
    "status": [
      "value1"
    ],
    "virsubnet_id": [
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
hcloud NAT ListPrivateNats --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  gateways.[N].id
    string    Specifies the private NAT gateway ID.
  gateways.[N].project_id
    string    Specifies the project ID.
  gateways.[N].name
    string    Specifies the private NAT gateway name.
  gateways.[N].description
    string    Provides supplementary information about the private NAT gateway.
  gateways.[N].spec
    string    Specifies the private NAT gateway specifications.
    The value can be:
    - Small: small
    - Medium: medium
    - Large: large
    - Extra-large: extra-large
    - Extra-xlarge: enterprise NAT gateway
  gateways.[N].status
    string    Specifies the private NAT gateway status.
    The value can be:
    - ACTIVE: The private NAT gateway is running properly.
    - FROZEN: The private NAT gateway is frozen.
    - INACTIVE：The private NAT gateway is inactive.
  gateways.[N].created_at
    string    Specifies when the private NAT gateway was created. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  gateways.[N].updated_at
    string    Specifies when the private NAT gateway was updated. It is a UTC time in the yyyy-mm-ddThh:mm:ssZ format.
  gateways.[N].downlink_vpcs.[N].vpc_id
    string    Specifies the ID of the VPC where the private NAT gateway resides.
  gateways.[N].downlink_vpcs.[N].virsubnet_id
    string    Specifies the ID of the subnet where the private NAT gateway resides.
  gateways.[N].downlink_vpcs.[N].ngport_ip_address
    string    Specifies the private IP address of the private NAT gateway.
  gateways.[N].tags.[N].key
    string    Specifies any tag that is not included. Each tag can contain a maximum of 10 keys, and each key can contain a maximum of 10 values. The structure body cannot be missing, and the key cannot be left blank or set to an empty string. Keys must be unique and values of a key must be unique. Resources not identified by different keys are in OR relationship, and values in one tag are in OR relationship. If no filtering condition is specified, full data is returned.
  gateways.[N].tags.[N].value
    string    Specifies the request ID.
  gateways.[N].enterprise_project_id
    string    Specifies the ID of the enterprise project that is associated with the private NAT gateway when the private NAT gateway is created.
  gateways.[N].rule_max
    integer    Specifies the maximum number of rules.
  gateways.[N].transit_ip_pool_size_max
    integer    Specifies the maximum number of transit IP addresses in a transit IP address pool.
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
  "gateways": [
    {
      "created_at": "2019-04-22T08:47:13",
      "description": "private-nat-gateway-description1",
      "downlink_vpcs": [
        {
          "ngport_ip_address": "10.0.0.17",
          "virsubnet_id": "373979ee-f4f0-46c5-80e3-0fbf72646b70",
          "vpc_id": "3cb66d44-9f75-4237-bfff-e37b14d23ad2"
        }
      ],
      "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
      "id": "14338426-6afe-4019-996b-3a9525296e11",
      "name": "private-nat-gateway-name1",
      "project_id": "70505c941b9b4dfd82fd351932328a2f",
      "rule_max": 20,
      "spec": "Small",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "transit_ip_pool_size_max": 1,
      "updated_at": "2019-04-22T08:47:13"
    },
    {
      "created_at": "2019-04-22T09:06:54",
      "description": "private-nat-gateway-description2",
      "downlink_vpcs": [
        {
          "ngport_ip_address": "10.0.0.18",
          "virsubnet_id": "373979ee-f4f0-46c5-80e3-0fbf72646b70",
          "vpc_id": "3cb66d44-9f75-4237-bfff-e37b14d23ad2"
        }
      ],
      "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
      "id": "65995b8e-dcb7-4ab4-9931-bc3c95beec0a",
      "name": "private-nat-gateway-name2",
      "project_id": "70505c941b9b4dfd82fd351932328a2f",
      "rule_max": 20,
      "spec": "Small",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "transit_ip_pool_size_max": 1,
      "updated_at": "2019-04-22T09:06:54"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "14338426-6afe-4019-996b-3a9525296e11"
  },
  "request_id": "a7b00469-5a31-4274-bb10-59167243383e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
