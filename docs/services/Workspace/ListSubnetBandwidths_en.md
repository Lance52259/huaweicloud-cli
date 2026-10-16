# ListSubnetBandwidths

Queries the Workspace bandwidth list.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/bandwidths`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth_id
    optional    string    query    Workspace bandwidth ID.
  --bandwidth_name
    optional    string    query    Workspace bandwidth name.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --limit
    optional    integer    query    Limits the quantity of returned desktops in pagination query. If this parameter is not specified, all records that meet the search criteria are returned.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --subnet_id
    optional    string    query    Subnet ID.
  --vpc_id
    optional    string    query    VPC ID.
```

## Examples

1. Run `hcloud Workspace ListSubnetBandwidths --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListSubnetBandwidths --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "bandwidth_id": "value",
    "bandwidth_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "subnet_id": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud Workspace ListSubnetBandwidths --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  bandwidths.[N].bandwidth_id
    string    Workspace bandwidth ID.
  bandwidths.[N].bandwidth_name
    string    Workspace bandwidth name.
  bandwidths.[N].charge_mode
    string    Workspace bandwidth billing mode.
  bandwidths.[N].size
    integer    Workspace bandwidth size.
  bandwidths.[N].vpc_id
    string    VPC ID.
  bandwidths.[N].vpc_name
    string    VPC name.
  bandwidths.[N].subnet_id
    string    Subnet ID.
  bandwidths.[N].subnet_name
    string    Subnet name.
  bandwidths.[N].enterprise_project_id
    string    Enterprise project ID.
  bandwidths.[N].created_at
    string    Creation time.
  bandwidths.[N].order_id
    string    Order ID.
  bandwidths.[N].status
    string    Status.
    - **CREATING**: being created
    - **ACTIVE**: in use
    - **INACTIVE**: disabled
    - **UPDATING**: being updated
    - **DELETING**: being deleted
  bandwidths.[N].control_mode
    string    Status.
    - **BLACK**: blacklist control
    - **WHITE**: whitelist control
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bandwidths": [
    {
      "bandwidth_id": "string",
      "bandwidth_name": "string",
      "charge_mode": "string",
      "control_mode": "string",
      "created_at": "string",
      "enterprise_project_id": "string",
      "order_id": "string",
      "size": 0,
      "status": "string",
      "subnet_id": "string",
      "subnet_name": "string",
      "vpc_id": "string",
      "vpc_name": "string"
    }
  ],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
