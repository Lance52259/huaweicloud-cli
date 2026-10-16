# CreateCluster

This API is used to create a cluster that will be bound to compute resources specified by users.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/migration/instances/{{instance_id}}/clusters`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --instance_id
    required    string    path    DataArts Studio InstanceId.
  --charge_mode
    required    integer    body    Cluster billing mode. It can only be set to **1**, indicating that billing is based on CU hours.
  --cluster_name
    required    string    body    New cluster name. The name can contain only digits, letters, and underscores (_), but cannot consist entirely of digits or start with an underscore. The length ranges from 1 to 128 characters.
    Note: Cluster names are case-insensitive. The system automatically converts them to lowercase.
  --flavor_id
    required    string    body    Cluster specifications.
  --cidr_in_vpc
    optional    string    body    VPC CIDR block of the queue. The recommended CIDR blocks are: 10.0.0.0/8–28, 172.16.0.0/12–28, and 192.168.0.0/16–28.
  --description
    optional    string    body    Cluster description.
  --workspaces.[N]
    optional    array<string>    body    Workspace ID to which the cluster needs to be bound.
```

## Examples

1. Run `hcloud DataArtsStudio CreateCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateCluster --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "charge_mode": 1,
    "cidr_in_vpc": "value",
    "cluster_name": "value",
    "description": "value",
    "flavor_id": "value",
    "workspaces": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  is_success
    boolean    Whether the request is executed successfully. The value **true** indicates that the request is executed successfully.
  message
    string    System prompt. This parameter may be empty when the request is executed successfully.
  cluster_name
    string    Name of the newly created cluster.
  job_id
    string    Asynchronous job ID, which is used to query the job status.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "cluster_name": "cluster1",
  "is_success": true,
  "job_id": "job_id",
  "message": ""
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DMR.00002",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
