# PayForDgcOneKey

This API is used to buy a DataArts Studio instance with a few clicks.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/instances/onekey-purchase`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    required    string    body    AZ
  --eps_id
    required    string    body    Enterprise project ID
  --instance_name
    required    string    body    Instance name
  --is_auto_renew
    required    integer    body    Whether to renew the subscription
  --net_id
    required    string    body    Subnet ID
  --period_num
    required    integer    body    Period
  --period_type
    required    integer    body    Period type, day, month, or year
  --region_id
    required    string    body    Region ID
  --resource_spec_code
    required    string    body    Instance specifications code
  --security_group_id
    required    string    body    Security group ID
  --vpc_id
    required    string    body    Virtual NIC ID
  --binding_instance_id
    optional    string    body    ID of the instance to which the incremental package is bound
  --cdm_version
    optional    string    body    CDM version
  --cloud_service_type
    optional    string    body    Cloud service type
  --commodity_id
    optional    string    body    Order ID
  --extesion_package_type
    optional    string    body    Incremental package type
  --product_id
    optional    string    body    Product ID
  --promotion_info
    optional    string    body    Promotion information
  --resource_type
    optional    string    body    Resource type
  --tags.[N].key
    optional    string    body    Key
  --tags.[N].value
    optional    string    body    Value
```

## Examples

1. Run `hcloud DataArtsStudio PayForDgcOneKey --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio PayForDgcOneKey --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "availability_zone": "value",
    "binding_instance_id": "value",
    "cdm_version": "value",
    "cloud_service_type": "value",
    "commodity_id": "value",
    "eps_id": "value",
    "extesion_package_type": "value",
    "instance_name": "value",
    "is_auto_renew": 1,
    "net_id": "value",
    "period_num": 1,
    "period_type": 1,
    "product_id": "value",
    "promotion_info": "value",
    "region_id": "value",
    "resource_spec_code": "value",
    "resource_type": "value",
    "security_group_id": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio PayForDgcOneKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Order ID
  resource_id
    string    Instance ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
