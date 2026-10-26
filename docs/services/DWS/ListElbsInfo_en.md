# ListElbsInfo

Query the available ELB list. This API is a wrapper of the ELB OpenAPI, with some filtering for DWS, and does not include ELBs already bound to other DWS clusters.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/elbs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Parameter Description**:
    Number of records on each page.
    **Constraints**:
    N/A.
    **Value Range**:
    Greater than 0.
    **Default Value**:
    10
  --offset
    optional    integer    query    **Parameter Description**:
    Offset, which starts from 0 and equals the page number minus 1.
    **Constraints**:
    N/A.
    **Value Range**:
    Greater than or equal to 0.
    **Default Value**:
    0
  --subnet_id
    optional    string    query    **Parameter Description**:
    Subnet ID.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --vpc_id
    optional    string    query    **Parameter Description**:
    VPC ID.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS ListElbsInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ListElbsInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "subnet_id": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS ListElbsInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  elbs.[N].id
    string    **Parameter Description**:
    ELB ID.
    **Value Range**:
    N/A.
  elbs.[N].cluster_id
    string    **Parameter Description**:
    Cluster ID.
    **Value Range**:
    36-digit UUID.
  elbs.[N].name
    string    **Parameter Description**:
    ELB name.
    **Value Range**:
    N/A.
  elbs.[N].description
    string    **Parameter Description**:
    ELB description.
    **Value Range**:
    N/A.
  elbs.[N].vip_address
    string    **Parameter Description**:
    ELB address.
    **Value Range**:
    N/A.
  elbs.[N].vip_subnet_id
    string    **Parameter Description**:
    Subnet ID.
    **Value Range**:
    N/A.
  elbs.[N].tenant_id
    string    **Parameter Description**:
    Tenant ID.
    **Value Range**:
    N/A.
  elbs.[N].type
    string    **Parameter Description**:
    ELB type.
    **Value Range**:
    Internal: Dedicated.
    External: Shared.
  elbs.[N].admin_state_up
    boolean    **Parameter Description**:
    Management status of the ELB.
    **Value Range**:
    true: In use
    false: Not in use
  elbs.[N].bandwidth
    integer    **Parameter Description**:
    Bandwidth information.
    **Value Range**:
    Non-negative integer greater than or equal to 0.
  elbs.[N].vpc_id
    string    **Parameter Description**:
    VPC ID.
    **Value Range**:
    N/A.
  elbs.[N].ip_target_enable
    boolean    **Parameter Description**:
    Whether cross-VPC binding is supported.
    **Value Range**:
    N/A.
  count
    integer    **Parameter Description**:
    Total number.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "elbs": [
    {
      "admin_state_up": true,
      "bandwidth": 0,
      "id": "f49170e1-be96-426a-8a53-952f6b82972f",
      "ip_target_enable": false,
      "name": "elb-y30024403-128clu",
      "vip_address": "192.168.142.236",
      "vpc_id": "301f66cf-af45-4b1c-b465-c2f0cc43f057"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
