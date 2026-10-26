# ListCommonPools

Query the public pool list

- Service: EIP (EIP)
- API Version: v3
- Request: `GET /v3/{{project_id}}/eip/publicip-pools/common-pools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fields
    optional    array<string>    query    Display in the form"fields=id&fields=name&..."
     Supported field：id/name/status/type/used/allow_share_bandwidth_types/public_border_group
  --limit
    optional    integer    query    Number of returned items on each pageValue range: 0 to [2000]. 2000 is the difference item of the site. The specific value is determined by the site.
  --name
    optional    string    query    Public pool name
  --offset
    optional    integer    query    Start resource sequence number of the page-based query
  --public_border_group
    optional    string    query    whether the public pool is at the center or at the edge
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP ListCommonPools/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP ListCommonPools/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fields": [
      "value1"
    ],
    "limit": 1,
    "name": "value",
    "offset": 1,
    "public_border_group": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP ListCommonPools/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  common_pools.[N].name
    string    public pool name
  common_pools.[N].status
    string    status
  common_pools.[N].type
    string    public pool type, such as bgp and sbgp
  common_pools.[N].used
    integer    indicates the number of used IP addresses.
  common_pools.[N].public_border_group
    string    Function description: resources at the central site or edge site
    Value range: center and edge site name
    Constraint: The publicip can be bound to only resources with the same field.
  common_pools.[N].id
    string    public pool ID. The value is not displayed by default.
  common_pools.[N].allow_share_bandwidth_types.[N]
    array<string>    Function description: Indicates the list of shared bandwidth types that the public IP address can be added to. If the list is empty, the list is
    The public IP address cannot be added to any shared bandwidth.
    Constraint: The public IP address can be added only to the shared bandwidth of the bandwidth type.
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "common_pools": [
    {
      "allow_share_bandwidth_types": [
        "share"
      ],
      "name": "5_bgp",
      "public_border_group": "center",
      "status": "active",
      "type": "bgp",
      "used": 99
    }
  ],
  "request_id": "4a06c169-cc67-4d94-a786-2d70ef09b100"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
