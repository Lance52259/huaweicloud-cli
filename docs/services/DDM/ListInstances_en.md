# ListInstances

This API is used to query DDM instances.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v1/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records displayed on each page. The value is greater than 0 and not greater than 128. The default value is 10.
  --offset
    optional    integer    query    Which page the server starts returning items. The start value cannot be less than 0. The default value is 0.
```

## Examples

```bash
hcloud DDM ListInstances --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_num
    integer    Number of DDM instances of a tenant.
  instances.[N].access_ip
    string    Address for accessing the DDM instance
  instances.[N].access_port
    string    Port for accessing the DDM instance.
  instances.[N].available_zone
    string    AZ name.
  instances.[N].core_count
    string    Number of CPUs.
  instances.[N].created
    string    Time when the DDM instance was created. The time must be in the format of "yyyy-mm-dd Thh:mm:ssZ".
    
    T indicates the separator between the calendar and the hourly notation of time. Z indicates Coordinated Universal Time (UTC).
  instances.[N].enable_ssl
    boolean    Whether the instance enable SSL.
  instances.[N].engine_version
    string    Engine version (core version).
  instances.[N].enterprise_project_id
    string    Enterprise project ID.
  instances.[N].error_msg
    string    Response message. This parameter is not returned if no abnormality occurs.
  instances.[N].flavor_ref
    string    Resource specification code of the new node class.
  instances.[N].id
    string    DDM instance ID.
  instances.[N].name
    string    Instance name.
  instances.[N].node_count
    integer    Number of nodes.
  instances.[N].node_status
    string    Node status
  instances.[N].order_id
    string    Order ID of the yearly/monthly DDM instance.
  instances.[N].project_id
    string    Project ID of a tenant in a region.
  instances.[N].ram_capacity
    string    Memory size in GB.
  instances.[N].security_group_id
    string    Security group ID.
  instances.[N].status
    string    DDM instance status.
  instances.[N].subnet_id
    string    Subnet ID.
  instances.[N].updated
    string    Time when the DDM instance is last updated, which is in the same format as created.
  instances.[N].vpc_id
    string    VPC ID.
  page_no
    integer    Current page.
  page_size
    integer    Data records on the current page.
  total_page
    integer    Total number of pages.
  total_record
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_num": 26,
  "instances": [
    {
      "access_ip": "192.168.23.143",
      "access_port": "5066",
      "available_zone": "az1xahz",
      "core_count": "2",
      "created": "2021-12-14T07:46:22+0000",
      "enable_ssl": false,
      "engine_version": "3.0.8",
      "enterprise_project_id": "0",
      "flavor_ref": "dm.c6.large.x",
      "id": "73f27bb0b26d4a79a9b0c58a4c700c4fin09",
      "name": "ddm-36c7",
      "node_count": 1,
      "node_status": "RUNNING",
      "project_id": "055d9f4ee780d4d42f96c01c1bc3c50c",
      "ram_capacity": "4",
      "security_group_id": "fbdff89d-32fe-45a4-832b-115ac4bfaac9",
      "status": "RUNNING",
      "subnet_id": "20c2d83c-755b-42a2-846a-4688eb35d1a7",
      "updated": "2021-12-14T10:11:22+0000",
      "vpc_id": "1d9441c5-1a4b-431d-9edb-bf3564a83e74"
    }
  ],
  "page_no": 3,
  "page_size": 1,
  "total_page": 26,
  "total_record": 26
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
