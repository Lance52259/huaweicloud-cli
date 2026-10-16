# ShowCcspCluster

This API is used to obtain the cryptographic service cluster information.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cryptographic service cluster ID.
```

## Examples

```bash
hcloud CPCS ShowCcspCluster --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Job ID.
  project_id
    string    Project ID.
  domain_id
    string    Account ID.
  task_details.[N]
    array<object>    Task details.
  ccsp_id
    string    CCSP cluster ID.
  distributed_type
    string    Distribution type.
  cluster_id
    string    Cluster ID.
  cluster_name
    string    Cluster name.
  service_type
    string    Service to which the cluster belongs.
  type
    string    Cluster type, which can be:
    - **SHARED**: shared application
    - **EXCLUSIVE**: exclusive application
  instance_num
    integer    Number of service instances in the cluster.
  status
    string    Cluster status.
  progress_info
    string    Progress information.
  vsm_num
    integer    Number of VSM instances used by the cluster.
  create_time
    integer    UNIX timestamp when the cluster is created, in ms.
  shared_ccsp
    boolean    Whether CCSP is shared.
  enterprise_project_id
    string    Enterprise project ID.
  az
    string    az
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "az": null,
  "ccsp_id": "496745abc7dd44cda0d6af64555c750c",
  "cluster_id": "f05e0ae4b4bb442c82d4b8a0f16c4f84",
  "cluster_name": "fvgbhnm",
  "create_time": 1752826659000,
  "distributed_type": "NORMAL",
  "domain_id": "3bab8e245e854f68af5967c00dd43127",
  "enterprise_project_id": null,
  "instance_num": 1,
  "progress_info": null,
  "project_id": "d4e559b49b3b403da5279723299ed4a6",
  "service_type": "COLLA_SIGN",
  "shared_ccsp": true,
  "status": "RUNNING",
  "task_details": null,
  "task_id": "e864d1df-ed0f-4b99-b01a-045802ce40a0",
  "type": "EXCLUSIVE",
  "vsm_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
