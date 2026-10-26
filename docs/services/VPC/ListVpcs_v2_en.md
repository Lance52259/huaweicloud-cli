# ListVpcs

This API is used to query VPCs. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v1/{{project_id}}/vpcs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Enterprise project ID. This field can be used to filter out the VPCs associated with a specified enterprise project. If this parameter is not specified, the VPCs associated with all enterprise projects are returned by default.
    
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project. To obtain the VPCs bound to all enterprise projects of the user, set this parameter to all_granted_eps.
  --id
    optional    string    query    VPC ID, which can be used to filter VPCs.
  --limit
    optional    integer    query    Number of records on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListVpcs/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListVpcs/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListVpcs/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  vpcs.[N].id
    string    VPC ID
    The value is in UUID format with hyphens (-).
  vpcs.[N].name
    string    VPC name.
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
    Each VPC name of a tenant must be unique if the VPC name is not left blank.
  vpcs.[N].cidr
    string    Available IP address ranges for subnets in the VPC.
    The value can be:
    - 10.0.0.0/8-10.255.255.240/28
    - 172.16.0.0/12-172.31.255.240/28
    - 192.168.0.0/16-192.168.255.240/28
    If cidr is not specified, it is left empty by default.
    The value must be in IPv4 CIDR format, for example, 192.168.0.0/16.
  vpcs.[N].description
    string    VPC description.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  vpcs.[N].routes.[N].destination
    string    Rout destination.
    IP address range.
    Only the default route can be configured and its value can only be 0.0.0.0/0.
  vpcs.[N].routes.[N].nexthop
    string    Next hop IP address.
    IPv4 address.
    The next hop can only be set to IP addresses in the associated subnets.
  vpcs.[N].status
    string    VPC status.
    The value can be:
    - CREATING: The VPC is being created.
    - OK: The VPC is created successfully.
  vpcs.[N].enterprise_project_id
    string    Enterprise project ID.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  vpcs.[N].tenant_id
    string    Project ID
  vpcs.[N].created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  vpcs.[N].updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  vpcs.[N].block_service_endpoint_states
    string    By default, resources in a VPC can access service endpoints over a private network. Enabling this function disables private network access. 
    Cloud services, including SWR, LTS, HSS, AOM, APM, OBS, and API Gateway, cannot be accessed.
    Range:
    off: The function is disabled.
    on: The function is enabled.
  vpcs.[N].enable_network_address_usage_metrics
    boolean    Definition: Whether to monitor the IPv4 address usage of all subnets in a VPC.
    Range:
    true: This function is enabled.
    false: This function is disabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "vpcs": [
    {
      "cidr": "192.168.0.0/16",
      "description": "desc",
      "enterprise_project_id": "0635d733-c12d-4308-ba5a-4dc27ec21038",
      "id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85",
      "name": "222",
      "routes": [],
      "status": "OK"
    },
    {
      "cidr": "192.168.0.0/16",
      "description": "desc",
      "enterprise_project_id": "0",
      "id": "99d9d709-8478-4b46-9f3f-2206b1023fd3",
      "name": "vpc",
      "routes": [],
      "status": "OK"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
