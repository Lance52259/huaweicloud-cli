# ListDdms

Query instance list

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Parameter Explanation**：
    
    Pagination parameters: Number of records per page.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Greater than 0 and less than or equal to 128.
    
    **Default Value**：
    
    The default value is 10.
  --offset
    optional    integer    query    **Parameter Explanation**：
    
    Page parameter: Starting value.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Greater than or equal to 0.
    
    **Default Value**：
    
    The default value is 0.
```

## Examples

```bash
hcloud DDM ListDdms --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_num
    integer    **Parameter Explanation**：
    
    Number of instances.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].access_ip
    string    **Parameter Explanation**：
    
    Access IP.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].access_port
    string    **Parameter Explanation**：
    
    Access the port.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].admin_user_name
    string    **Parameter Explanation**：
    
    Administrator account.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].available_zone
    string    **Parameter Explanation**：
    
    Availability Zone.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].core_count
    string    **Parameter Explanation**：
    
    Audit.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].description
    string    **Parameter Explanation**：
    
    Description.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].enable_ssl
    boolean    **Parameter Explanation**：
    
    if support SSL
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].engine_version
    string    **Parameter Explanation**：
    
    Engine version.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].enterprise_project_id
    string    **Parameter Explanation**：
    
    Enterprise project ID.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].error_msg
    string    **Parameter Explanation**：
    
    Error message.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].flavor_ref
    string    **Parameter Explanation**：
    
    Specification code.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].id
    string    **Parameter Explanation**：
    
    Instance ID.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].maintenance_time
    string    **Parameter Explanation**：
    
    Maintenance time.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].name
    string    **Parameter Explanation**：
    
    Instance name.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].node_count
    integer    **Parameter Explanation**：
    
    Number of nodes.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].node_status
    string    **Parameter Explanation**：
    
    Node status.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].order_id
    string    **Parameter Explanation**：
    
    Order ID.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].project_id
    string    **Parameter Explanation**：
    
    Project ID.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].ram_capacity
    string    **Parameter Explanation**：
    
    Memory size.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].security_group_id
    string    **Parameter Explanation**：
    
    Security group ID.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].status
    string    **Parameter Explanation**：
    
    Instance status.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].subnet_id
    string    **Parameter Explanation**：
    
    Subnet ID.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].tags.[N].key
    string    **Parameter Explanation**：
    
    Label name.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].tags.[N].value
    string    **Parameter Explanation**：
    
    Tag value.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].updated
    string    **Parameter Explanation**：
    
    Update time.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].vpc_id
    string    **Parameter Explanation**：
    
    Virtual private cloud ID.
    
    **Parameter Range**：
    
    Not applicable.
  page_no
    integer    **Parameter Explanation**：
    
    Page number.
    
    **Parameter Range**：
    
    Not applicable.
  page_size
    integer    **Parameter Explanation**：
    
    Page size.
    
    **Parameter Range**：
    
    Not applicable.
  total
    integer    **Parameter Explanation**：
    
    Total number of instances.
    
    **Parameter Range**：
    
    Not applicable.
  total_page
    integer    **Parameter Explanation**：
    
    Total number of pages.
    
    **Parameter Range**：
    
    Not applicable.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "access_ip": "172.16.244.143",
      "access_port": "5066",
      "available_zone": "cn-southwest-244d",
      "core_count": 4,
      "created": "2026-01-15T03:19:38+0000",
      "enable_ssl": false,
      "engine_version": "3.1.3.0",
      "enterprise_project_id": 0,
      "flavor_ref": "ddm.c6.xlarge.2",
      "id": "c4bb9a03f1xxxxxxxxxx690ff3d07cb9in09",
      "name": "ddm-c3kuorong",
      "node_count": 2,
      "node_status": "RUNNING,RUNNING",
      "project_id": "a8e2a5e2a6xxxxxxxxxx5af5b9ddabe5",
      "ram_capacity": 8,
      "security_group_id": "7932c40f-1xxxxxxxxxx104-383e38b9cd49",
      "status": "RUNNING",
      "subnet_id": "064ffac9-5xxxxxxxxxx22f-35d4d7ec695d",
      "tags": [],
      "updated": "2026-01-17T13:21:54+0000",
      "vpc_id": "50dd8a41-6xxxxxxxxxx596-2fce22655cb0"
    },
    {
      "access_ip": "172.16.243.90",
      "access_port": "5066",
      "available_zone": "cn-southwest-244d",
      "core_count": 16,
      "created": "2026-01-14T06:19:45+0000",
      "enable_ssl": false,
      "engine_version": "3.1.8.1",
      "enterprise_project_id": 0,
      "flavor_ref": "ddm.c6.4xlarge.2",
      "id": "992bbb96eaxxxxxxxxxx9681401cadedin09",
      "name": "ddm-ac8test",
      "node_count": 1,
      "node_status": "RUNNING",
      "project_id": "a8e2a5e2a6xxxxxxxxxx5af5b9ddabe5",
      "ram_capacity": 32,
      "security_group_id": "7932c40f-1xxxxxxxxxx104-383e38b9cd49",
      "status": "RUNNING",
      "subnet_id": "064ffac9-5xxxxxxxxxx22f-35d4d7ec695d",
      "tags": [],
      "updated": "2026-01-17T13:21:54+0000",
      "vpc_id": "0dd8a41-6exxxxxxxxxx96-2fce22655cb0"
    }
  ],
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200412",
  "error_msg": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
