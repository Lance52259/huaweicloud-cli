# CheckQuota

Verifies the quota. Before purchasing a server, you can call this API to check whether the server resources are sufficient.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/check/quota`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --disk_num
    required    integer    query    Number of disks required by a single instance (a maximum of one system disk and 10 data disks)
  --disk_size
    required    integer    query    Disk size required by a single instance (a maximum of one system disk of 1024 GB and 10 data disks of 32,768 GB)
  --product_id
    required    string    query    Product ID
  --subscription_num
    required    integer    query    Total number of instances to be created and purchased
  --cluster_id
    optional    string    query    ID of the cloud-based dedicated distributed storage pool
  --deh_id
    optional    string    query    Host ID.
  --flavor_id
    optional    string    query    Specification ID.
  --is_period
    optional    boolean    query    Whether the monthly/yearly subscription is used
```

## Examples

1. Run `hcloud WorkspaceApp CheckQuota --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp CheckQuota --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "deh_id": "value",
    "disk_num": 1,
    "disk_size": 1,
    "flavor_id": "value",
    "is_period": true,
    "product_id": "value",
    "subscription_num": 1
  }
}
```

```bash
hcloud WorkspaceApp CheckQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_enough
    boolean    Indicates whether quotas are enough. The options can be **true** (yes) and **false** (no).
  quota_remainder.[N].type
    string    Quota – Resource type:
    - **GPU_INSTANCES**: number of GPU resource instances
    - **INSTANCES**: number of common instances
    - **VOLUME_GIGABYTES**: total disk capacity, in GB
    - **VOLUMES**: number of disks
    - **CORES**: number of CPUs
    - **MEMORY**: memory capacity, in MB
  quota_remainder.[N].remainder
    integer    Remaining quota.
  quota_remainder.[N].need
    integer    Required quota.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_enough": true,
  "quota_remainder": [
    {
      "need": 1,
      "remainder": 490,
      "type": "INSTANCES"
    },
    {
      "need": 60,
      "remainder": 69360,
      "type": "VOLUME_GIGABYTES"
    },
    {
      "need": 1,
      "remainder": 9990,
      "type": "VOLUMES"
    },
    {
      "need": 2,
      "remainder": 39980,
      "type": "CORES"
    },
    {
      "need": 4096,
      "remainder": 99959040,
      "type": "MEMORY"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
