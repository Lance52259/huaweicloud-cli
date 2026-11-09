# CreateGraph2

This API is used to create a graph.

- Service: GES (GES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/graphs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --graph.crypt_algorithm
    required    string    body    Graph instance cryptography algorithm.
  --graph.enable_https
    required    boolean    body    Whether to enable the security mode. This mode may damage GES performance greatly.
  --graph.graph_size_type_index
    required    string    body    Graph size type index
  --graph.name
    required    string    body    A graph name must start with a letter and contains 4 to 50 characters consisting of letters, digits, hyphens (-), and underscores (_). It cannot contain special characters.
  --graph.security_group_id
    required    string    body    Security group ID
  --graph.subnet_id
    required    string    body    Subnet ID in the VPC
  --graph.vpc_id
    required    string    body    VPC ID
  --graph.arch
    optional    string    body    Graph instance's CPU architecture type. The value can be x86_64 or aarch64. The default value is x86_64.
  --graph.capacity_ratio
    optional    integer    body    Capacity rate of a graph. This parameter is only available for 10-billion-edge graphs of the database edition since version 2.3.18.
  --graph.enable_full_text_index
    optional    boolean    body    Whether to enable full-text index control for the created graph. The default value is false, indicating that full-text index control is disabled. If this parameter is set to true, full-text indexes are available for 1-billion-edge-pro graphs, and a Cloud Search Service (CSS) cluster will be created when you create a graph.
  --graph.enable_hyg
    optional    boolean    body    Whether to enable HyG for the graph. This parameter is available for database edition graphs only.
  --graph.enable_multi_az
    optional    boolean    body    Whether the created graph supports the cross-AZ mode. The default value is false. If the value is true, the system will create the ECSs in the graph in two AZs.
  --graph.enable_multi_label
    optional    boolean    body    Whether multi-labeling is enabled.
  --graph.enable_rbac
    optional    boolean    body    Whether to enable granular permission control for the created graph. The default value is false, indicating that granular permission control is disabled. If this parameter is set to true, no user has the permission to access the graph. To access the graph, you need to call the granular permission control API of the service plane to set the required permissions.
  --graph.encryption.enable
    optional    boolean    body    Whether to enable data encryption The value can be true or false. The default value is false.
  --graph.encryption.master_key_id
    optional    string    body    ID of the customer master key created by DEW in the project corresponding to the graph creation
  --graph.is_dynamic_graph
    optional    boolean    body    is dynamic graph
  --graph.lts_operation_trace.audit_log_group_name
    optional    string    body    LTS log group name
  --graph.lts_operation_trace.enable_audit
    optional    boolean    body    Whether to enable graph audit. The default value is false.
  --graph.product_type
    optional    string    body    Graph type. The value can be InMemory (default value) or Persistence. If graph_size_type_index is 6, the value must be Persistence.
  --graph.public_ip.eip_id
    optional    string    body    ID of an EIP. When publicBindType is set to bind_existing, its value is the ID of an EIP that has been created but has not been bound. When publicBindType is set to auto_assign, its value is set to null.
  --graph.public_ip.public_bind_type
    optional    string    body    Binding type of an EIP
  --graph.sort_key_type
    optional    string    body    SortKey type of persistent layout data. You can configure different SortKey values to distinguish duplicate edges. (edges with the same source, destination, and label). This parameter is required only for persistent graphs. The values are as follows:
    - int：Integer
    - string：A string of 40 bytes or less
    - varString：A string of any length. If the length is too long, the read and write performance is affected. It is recommended that the length be less than 1 KB. The maximum length is 2 KB.
  --graph.sys_tags.[N].key
    optional    string    body    Key of the enterprise project. The value is _sys_enterprise_project_id.
  --graph.sys_tags.[N].value
    optional    string    body    Enterprise project ID. You can obtain it from the enterprise project.
  --graph.tags.[N].key
    optional    string    body    Tag key
  --graph.tags.[N].value
    optional    string    body    Tag value
  --graph.vertex_id_type.id_length
    optional    integer    body    This parameter is mandatory if id_type is fixedLengthString. The value ranges from 1 to 128.
  --graph.vertex_id_type.id_type
    optional    string    body    Vertex ID type. The value can be fixedLengthString or hash.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GES CreateGraph2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GES CreateGraph2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "graph": {
      "arch": "string",
      "capacity_ratio": 0,
      "crypt_algorithm": "string",
      "enable_full_text_index": true,
      "enable_https": true,
      "enable_hyg": true,
      "enable_multi_az": true,
      "enable_multi_label": true,
      "enable_rbac": true,
      "encryption": {
        "enable": true,
        "master_key_id": "string"
      },
      "graph_size_type_index": "string",
      "is_dynamic_graph": true,
      "lts_operation_trace": {
        "audit_log_group_name": "string",
        "enable_audit": true
      },
      "name": "string",
      "product_type": "string",
      "public_ip": {
        "eip_id": "string",
        "public_bind_type": "string"
      },
      "security_group_id": "string",
      "sort_key_type": "string",
      "subnet_id": "string",
      "sys_tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "vertex_id_type": {
        "id_length": 0,
        "id_type": "string"
      },
      "vpc_id": "string"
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
hcloud GES CreateGraph2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Graph ID
  name
    string    Graph name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "f1529b88-c958-493e-8452-fccfe932cde1",
  "name": "demo"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.7016",
  "error_msg": "The parameter [subnetId] is not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
