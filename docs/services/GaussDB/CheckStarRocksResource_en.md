# CheckStarRocksResource

This API is used to check StarRocks resources.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/starrocks/resource-check`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CheckStarRocksResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CheckStarRocksResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "createInstance",
    "resource": {
      "availability_zone": "cn-southwest-244d",
      "availability_zone_mode": "single",
      "be_flavor_ref": "gaussdb.sr-be.8xlarge.x86.4",
      "be_node_num": 3,
      "enterprise_project_id": 0,
      "fe_flavor_ref": "gaussdb.sr-fe.16xlarge.x86.4",
      "fe_node_num": 3,
      "instance_num": 1,
      "mode": "Cluster",
      "subnet_id": "8926baca-467a-4556-8603-b4077805ff9d"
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
hcloud GaussDB CheckStarRocksResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
