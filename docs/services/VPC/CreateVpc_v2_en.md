# CreateVpc

This API is used to create a VPC. 

- Service: VPC (VPC)
- API Version: v2
- Request: `POST /v1/{{project_id}}/vpcs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpc.block_service_endpoint_states
    optional    string    body    By default, resources in a VPC can access service endpoints over a private network. Enabling this function disables private network access. 
    Cloud services, including SWR, LTS, HSS, AOM, APM, OBS, and API Gateway, cannot be accessed.
    Range:
    off: The function is disabled.
    on: The function is enabled.
  --vpc.cidr
    optional    string    body    Available IP address ranges for subnets in the VPC.
    The value can be:
    - 10.0.0.0/8-10.255.255.240/28
    - 172.16.0.0/12-172.31.255.240/28
    - 192.168.0.0/16-192.168.255.240/28
    The value must be in IPv4 CIDR format, for example, 192.168.0.0/16.
  --vpc.description
    optional    string    body    VPC description.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --vpc.enable_network_address_usage_metrics
    optional    boolean    body    Definition: Whether to monitor the IPv4 address usage of all subnets in a VPC.
    Range:
    true: This function is enabled.
    false: This function is disabled.
  --vpc.enterprise_project_id
    optional    string    body    Enterprise project ID. When creating a VPC, you can associate an enterprise project ID with the VPC.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
    Default value: 0
  --vpc.name
    optional    string    body    VPC name.
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
    Each VPC name of a tenant must be unique if the VPC name is not left blank.
  --vpc.tags.[N]
    optional    array<string>    body    VPC resource tag. When creating a VPC, add a resource tag to the VPC.
    A maximum of 10 tags can be configured. key: tag name. value: tag value.
    [key*value]: The key and value of each tag are separated by asterisks (*).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC CreateVpc/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC CreateVpc/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "vpc": {
      "block_service_endpoint_states": "string",
      "cidr": "string",
      "description": "string",
      "enable_network_address_usage_metrics": true,
      "enterprise_project_id": "string",
      "name": "string",
      "tags": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC CreateVpc/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  vpc.id
    string    VPC ID
    The value is in UUID format with hyphens (-).
  vpc.name
    string    VPC name.
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
    Each VPC name of a tenant must be unique if the VPC name is not left blank.
  vpc.cidr
    string    Available IP address ranges for subnets in the VPC.
    The value can be:
    - 10.0.0.0/8-10.255.255.240/28
    - 172.16.0.0/12-172.31.255.240/28
    - 192.168.0.0/16-192.168.255.240/28
    If cidr is not specified, it is left empty by default.
    The value must be in IPv4 CIDR format, for example, 192.168.0.0/16.
  vpc.description
    string    VPC description.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  vpc.routes.[N].destination
    string    Rout destination.
    IP address range.
    Only the default route can be configured and its value can only be 0.0.0.0/0.
  vpc.routes.[N].nexthop
    string    Next hop IP address.
    IPv4 address.
    The next hop can only be set to IP addresses in the associated subnets.
  vpc.status
    string    VPC status.
    The value can be:
    - CREATING: The VPC is being created.
    - OK: The VPC is created successfully.
  vpc.enterprise_project_id
    string    Enterprise project ID.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  vpc.tenant_id
    string    Project ID
  vpc.created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  vpc.updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  vpc.block_service_endpoint_states
    string    By default, resources in a VPC can access service endpoints over a private network. Enabling this function disables private network access. 
    Cloud services, including SWR, LTS, HSS, AOM, APM, OBS, and API Gateway, cannot be accessed.
    Range:
    off: The function is disabled.
    on: The function is enabled.
  vpc.enable_network_address_usage_metrics
    boolean    Definition: Whether to monitor the IPv4 address usage of all subnets in a VPC.
    Range:
    true: This function is enabled.
    false: This function is disabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "vpc": {
    "cidr": "192.168.0.0/16",
    "description": "test",
    "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
    "id": "99d9d709-8478-4b46-9f3f-2206b1023fd3",
    "name": "vpc",
    "routes": [],
    "status": "CREATING"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
