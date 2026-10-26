# ListTenantVpcIgws

Querying the Virtual IGW List of a Specified Tenant

- Service: EIP (EIP)
- API Version: v3
- Request: `GET /v3/{{project_id}}/geip/vpc-igws`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fields
    optional    array<string>    query    In the form of \"fields=id&fields=project_id&...\", Supported fields: id/project_id/vpc_id/created_at/updated_at/name
  --id
    optional    string    query    Virtual IGW UUID
  --limit
    optional    integer    query    Number of records returned on each page. 0–[2000]. The value 2000 is a site-specific item. The value depends on the site.
  --marker
    optional    string    query    Pagination start point
  --name
    optional    string    query    Name of the virtual IGW.
  --offset
    optional    integer    query    Pagination start point
  --sort_dir
    optional    string    query    Sort Direction
     Value range: asc, desc
  --sort_key
    optional    string    query    Sorting, in the form of "sort_key=i2a_id&sort_dir=asc"
     Supported fields: id/created_at/updated_at
  --vpc_id
    optional    string    query    Virtual IGW VPC ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP ListTenantVpcIgws/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP ListTenantVpcIgws/v3 --skeleton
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
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP ListTenantVpcIgws/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  vpc_igws.[N].id
    string    Virtual IGW UUID
  vpc_igws.[N].project_id
    string    Indicates the tenant ID of the virtual IGW.
  vpc_igws.[N].vpc_id
    string    VPC ID of the virtual IGW.
  vpc_igws.[N].name
    string    Name of the virtual IGW
  vpc_igws.[N].created_at
    string    Creation time
  vpc_igws.[N].updated_at
    string    Update Time
  vpc_igws.[N].network_id
    string    Create the subnet of the VPC used by the IGW.
  vpc_igws.[N].enable_ipv6
    boolean    Whether IPv6 is enabled
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "6d81f3f0-1c4a-4fba-aaca-1b9e762125d4",
  "vpc_igws": [
    {
      "created_at": "2021-07-07T13:10:19",
      "enable_ipv6": false,
      "id": "33866d83-e3eb-4380-b58d-525a47031435",
      "name": "sd",
      "network_id": "c88b8567-bd23-4e75-9257-b3052bd51bc2",
      "project_id": "034627a12266434b891d718239c93380",
      "updated_at": "2021-07-07T13:10:19",
      "vpc_id": "c88b8567-bd23-4e75-9257-b3052bd51bc1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
