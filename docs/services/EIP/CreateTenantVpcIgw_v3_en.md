# CreateTenantVpcIgw

Creating a Virtual IGW

- Service: EIP (EIP)
- API Version: v3
- Request: `POST /v3/{{project_id}}/geip/vpc-igws`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fields
    optional    array<string>    query    In the form of \"fields=id&fields=project_id&...\", Supported fields: id/project_id/vpc_id/created_at/updated_at/name
  --vpc_igw.vpc_id
    required    string    body    vpcid
  --vpc_igw.add_route
    optional    boolean    body    Add Default Route
  --vpc_igw.enable_ipv6
    optional    boolean    body    Whether IPv6 is enabled
  --vpc_igw.name
    optional    string    body    Name of the virtual IGW
  --vpc_igw.network_id
    optional    string    body    Specifies the network ID of the VPC IGW.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP CreateTenantVpcIgw/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP CreateTenantVpcIgw/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "vpc_igw": {
      "add_route": true,
      "enable_ipv6": true,
      "name": "ds",
      "network_id": "33866d83-e3eb-4380-b58d-525a47031436",
      "vpc_id": "33866d83-e3eb-4380-b58d-525a47031435"
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "fields": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP CreateTenantVpcIgw/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  vpc_igw.id
    string    Virtual IGW UUID
  vpc_igw.project_id
    string    Indicates the tenant ID of the virtual IGW.
  vpc_igw.vpc_id
    string    VPC ID of the virtual IGW.
  vpc_igw.name
    string    Name of the virtual IGW
  vpc_igw.created_at
    string    Creation time
  vpc_igw.updated_at
    string    Update Time
  vpc_igw.network_id
    string    Create the subnet of the VPC used by the IGW.
  vpc_igw.enable_ipv6
    boolean    Whether IPv6 is enabled
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "request_id": "6d81f3f0-1c4a-4fba-aaca-1b9e762125d4",
  "vpc_igw": {
    "created_at": "2021-07-07T13:10:19",
    "enable_ipv6": false,
    "id": "33866d83-e3eb-4380-b58d-525a47031435",
    "name": "ds",
    "network_id": "c88b8567-bd23-4e75-9257-b3052bd51bc2",
    "project_id": "034627a12266434b891d718239c93380",
    "updated_at": "2021-07-07T13:10:19",
    "vpc_id": "c88b8567-bd23-4e75-9257-b3052bd51bc1"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
