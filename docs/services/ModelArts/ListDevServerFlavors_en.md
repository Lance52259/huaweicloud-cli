# ListDevServerFlavors

This API is used to obtain information about all available resource specifications in the system. It is used when you need to know the available resource specifications so that you can select proper configurations when creating or adjusting a Lite Server instance. Before using this API, ensure that you have logged in to the system and have the permission to query specifications. After the query, the API returns information about all available resource specifications, including the specification ID, CPU, memory, and storage. If you do not have the required permission or the system does not have available resource specifications, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dev-servers/flavors`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --arch
    optional    string    query    **Definition**: The CPU architecture of the specification
    **Constraints**: N/A
    **Range**:
    - **X86**
    - **ARM**
    **Default Value**: N/A
  --charging_mode
    optional    string    query    **Definition**: The billing mode
    **Constraints**: N/A
    **Range**:
    - **PRE_PAID**: Yearly/Monthly
    - **POST_PAID**: Pay-per-use
    **Default Value**: N/A
  --server_type
    optional    string    query    **Definition**: Service type
    **Constraints**: N/A
    **Range**:
    - **bms**: The resource type is Bare Metal Server (BMS).
    - **ecs**: The resource type is Elastic Cloud Server (ECS)
    - **hps**: The resource type is supernode server.
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ListDevServerFlavors --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  current
    integer    **Definition**: Current page number.
    **Constraints**: N/A
    **Default Value**: N/A
  data.[N].arch
    string    **Definition**: CPU architecture.
    **Constraints**: N/A
    **Range**:
    - **X86**: The CPU architecture is x86.
    - **ARM**: The CPU architecture is Arm.
    **Default Value**: N/A
  data.[N].availability_zone
    string    **Definition**: Partition name.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  data.[N].charging_mode
    string    **Definition**: Billing mode.
    **Constraints**: N/A
    **Range**:
    - **PRE_PAID**: yearly/monthly
    - **POST_PAID**: pay-per-use
    **Default Value**: N/A
  data.[N].count
    integer    **Definition**: Quantity.
    **Constraints**: N/A
    **Default Value**: N/A
  data.[N].flavor
    string    **Definition**: Specification name.
    **Constraints**: N/A
    **Default Value**: N/A
  data.[N].flavor_type
    string    **Definition**: Flavor type.
    **Constraints**: N/A
    **Default Value**: N/A
  data.[N].roce_num
    integer    **Definition**: Number of RoCEs.
    **Constraints**: N/A
    **Default Value**: N/A
  data.[N].server_type
    string    **Definition**: Service type.
    **Constraints**: N/A
    **Range**:
    - **bms**: The resource type is Bare Metal Server (BMS).
    - **ecs**: The resource type is Elastic Cloud Server (ECS)
    - **hps**: The resource type is supernode server.
    **Default Value**: N/A
  data.[N].sku_code
    string    **Definition**: Billing code.
    **Constraints**: N/A
    **Default Value**: N/A
  data.[N].specification
    string    **Definition**: Flavor details.
    **Constraints**: N/A
    **Default Value**: N/A
  data.[N].status
    string    **Definition**: Status.
    **Constraints**: N/A
    **Default Value**: N/A
  data.[N].is_sold_out
    boolean    **Definition**: Specifies whether it is sold out.
    **Constraints**: N/A.
    **Range**:
    - **true**: Sold out
    - **false**: Not sold out
    **Default Value**: **false**.
  pages
    integer    **Definition**: Total number of pages.
    **Constraints**: N/A
    **Default Value**: N/A
  size
    integer    **Definition**: Number of records on each page.
    **Constraints**: N/A
    **Default Value**: N/A
  total
    integer    **Definition**: Total number of records.
    **Constraints**: N/A
    **Default Value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current": 0,
  "data": [
    {
      "arch": "ARM",
      "availability_zone": "cn-southwest-283a",
      "charging_mode": "PRE_PAID",
      "count": 1,
      "flavor": "kat3ne-8.48xlarge.8.800t.matrix",
      "flavor_type": "ASCEND_SNT9C",
      "is_sold_out": false,
      "roce_num": 0,
      "server_type": "HPS",
      "sku_code": "modelarts.vm.cpu.free",
      "specification": "kat3ne-8.48xlarge.8.800t.matrix | 192cores | 2048GB | NPU: 8 * SNT9C/8*64GiB",
      "status": "ACTIVE"
    }
  ],
  "pages": 1,
  "size": 10,
  "total": 10
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
