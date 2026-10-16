# ShowGraph2

This API is used to query graph details by graph ID.

- Service: GES (GES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/graphs/{{graph_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --graph_id
    required    string    path    Graph ID
```

## Examples

```bash
hcloud GES ShowGraph2/v2 --cli-profile=profileName --project_id=value --graph_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  graph.id
    string    Graph ID
  graph.name
    string    Graph name
  graph.created_by
    string    Account of the graph creator
  graph.is_multi_az
    string    Whether to enable cross-AZ HA
  graph.region_code
    string    Region code
  graph.az_code
    string    AZ code
  graph.schema_path.[N].job_id
    string    Job ID corresponding to OBS file import
  graph.schema_path.[N].path
    string    OBS storage path, excluding OBS endpoint
  graph.schema_path.[N].status
    string    OBS file status
  graph.edgeset_path.[N].job_id
    string    Job ID corresponding to OBS file import
  graph.edgeset_path.[N].path
    string    OBS storage path, excluding OBS endpoint
  graph.edgeset_path.[N].status
    string    OBS file status
  graph.vertexset_path.[N].job_id
    string    Job ID corresponding to OBS file import
  graph.vertexset_path.[N].path
    string    OBS storage path, excluding OBS endpoint
  graph.vertexset_path.[N].status
    string    OBS file status
  graph.edgeset_format
    string    Format of the edge data file
  graph.edgeset_default_label
    string    Default label of the edge data file
  graph.vertexset_format
    string    Format of the vertex data file
  graph.vertexset_default_label
    string    Default label of the vertex data file
  graph.data_store_version
    string    Graph version
  graph.sys_tags.[N]
    array<string>    Enterprise project information. If this parameter is not specified, this function is disabled (default).
  graph.status
    string    Status code of a graph
  graph.action_progress
    string    Progress of graph creation
  graph.graph_size_type_index
    string    Graph size type index
  graph.vpc_id
    string    VPC ID
  graph.subnet_id
    string    Subnet ID in the VPC
  graph.security_group_id
    string    Security group ID
  graph.replication
    integer    Number of replicas. The default value is 1.
  graph.created
    string    Time when a graph is created
  graph.updated
    string    Time when a graph is updated
  graph.private_ip
    string    Floating IP address of a graph instance. Users can access the instance using the IP address through the ECS deployed on a private network.
  graph.public_ip
    string    Public network access address of a graph instance. Users can access the instance using the IP address from the Internet.
  graph.arch
    string    Graph instance's CPU architecture type. The value can be x86_64 or aarch64.
  graph.encrypted
    boolean    Whether to encrypt backup data. The default value is false, indicating that the backup data is not encrypted.
  graph.master_key_id
    string    User master key ID
  graph.master_key_name
    string    User master key name
  graph.enable_rbac
    boolean    Whether to enable granular permission control
  graph.enable_full_text_index
    boolean    Whether to enable full-text indexes
  graph.enable_hyg
    boolean    Whether to enable HyG. This parameter is available only for database edition graphs.
  graph.traffic_ip_list.[N]
    array<string>    Physical addresses of a graph instance for access from private networks. To prevent service interruption caused by floating IP address switchover, poll the physical IP addresses to access the graph instance.
  graph.crypt_algorithm
    string    Graph instance cryptography algorithm
  graph.enable_https
    boolean    Whether to enable the security mode. This mode may damage GES performance greatly.
  graph.tags.[N].key
    string    Tag key.
  graph.tags.[N].value
    string    Tag value
  graph.product_type
    string    Graph type. The value can be InMemory (default value) or Persistence. If graph_size_type_index is 6, the value must be Persistence.
  graph.vertex_id_type.id_type
    string    Vertex ID type. The value can be fixedLengthString or hash.
  graph.vertex_id_type.id_length
    integer    This parameter is mandatory if id_type is fixedLengthString. The value ranges from 1 to 128.
  graph.origin_graph_size_type_index
    string    Initial size of a graph. This parameter is returned in versions later than 2.3.15.
  graph.expand_time
    string    Time when a graph is expanded.
  graph.resize_time
    string    Time when a graph is resized.
  graph.enable_multi_label
    boolean    Whether multi-labeling is enabled.
  graph.capacity_ratio
    integer    Capacity rate of a graph. This parameter is only available for 10-billion-edge graphs of the database edition since version 2.3.18.
  graph.sort_key_type
    string    Sort key type of a graph. This parameter is unavailable for memory graphs.
  graph.enable_lts
    boolean    Indicates whether the LTS log function is enabled for the interconnected cloud service.
    
    - true: Log interconnection is being enabled.
    - false: The log interconnection is being disabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "graph": {
    "az_code": "cn-north-7c",
    "created": "2022-04-26T02:10:52",
    "created_by": "ei_ges_j00356469_01",
    "crypt_algorithm": "generalCipher",
    "data_store_version": "2.0.1",
    "edgeset_default_label": "",
    "edgeset_format": "",
    "enable_full_text_index": false,
    "enable_https": false,
    "enable_hyg": false,
    "enable_rbac": false,
    "encrypted": false,
    "graph_size_type_index": "0",
    "id": "1172f16c-63c7-4746-89b0-78972eddf706",
    "is_multi_az": "false",
    "name": "GES_UI_2_0_1",
    "private_ip": "192.168.0.123",
    "region_code": "cn-north-7",
    "replication": 0,
    "security_group_id": "7aa7c8c9-7443-4a01-abf5-8064b586f8f5",
    "status": "900",
    "subnet_id": "2b1755eb-d6d4-421f-88c0-cf6f0bc16801",
    "sys_tags": [
      "0"
    ],
    "traffic_ip_list": [
      "192.168.0.123"
    ],
    "updated": "2022-04-26T02:10:52",
    "vertexset_default_label": "",
    "vertexset_format": "",
    "vpc_id": "0ac6e3c3-2c9b-4296-84f7-6883cebc7b41"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.7006",
  "error_msg": "An internal error occurs in the underlying service of the graph engine."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
