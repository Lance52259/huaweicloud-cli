# CheckStarRocksResource

This API is used to check StarRocks resources.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/starrocks/resource-check`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --action
    required    string    body    Verification type. Only instance creation can be verified.
  --resource.availability_zone_mode
    required    string    body    AZ type. Only **single** is supported.
  --resource.be_flavor_ref
    required    string    body    Specification code of the backend node.
  --resource.be_node_num
    required    integer    body    Number of backend nodes.
  --resource.enterprise_project_id
    required    string    body    Enterprise project ID.
  --resource.fe_flavor_ref
    required    string    body    Specification code of the frontend node.
  --resource.fe_node_num
    required    integer    body    Number of frontend nodes.
  --resource.instance_num
    required    integer    body    Number of instances.
  --resource.mode
    required    string    body    Instance deployment mode.
  --resource.subnet_id
    required    string    body    Subnet ID. The HTAP instance subnet is also the TaurusDB instance subnet.
    To obtain the value, see [Querying Subnets] (https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html).
  --resource.availability_zone
    optional    string    body    AZ code. This parameter is optional. The AZ code correctness is verified.
```

## Examples

1. Run `hcloud GaussDB CheckStarRocksResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CheckStarRocksResource --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "resource": {
      "availability_zone": "value",
      "availability_zone_mode": "value",
      "be_flavor_ref": "value",
      "be_node_num": 1,
      "enterprise_project_id": "value",
      "fe_flavor_ref": "value",
      "fe_node_num": 1,
      "instance_num": 1,
      "mode": "value",
      "subnet_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CheckStarRocksResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    boolean    Check results.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": true
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
