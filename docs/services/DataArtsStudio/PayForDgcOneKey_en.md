# PayForDgcOneKey

This API is used to buy a DataArts Studio instance with a few clicks.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/instances/onekey-purchase`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio PayForDgcOneKey --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio PayForDgcOneKey --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availability_zone": "string",
    "binding_instance_id": "string",
    "cdm_version": "string",
    "cloud_service_type": "string",
    "commodity_id": "string",
    "eps_id": "string",
    "extesion_package_type": "string",
    "instance_name": "string",
    "is_auto_renew": 0,
    "net_id": "string",
    "period_num": 0,
    "period_type": 0,
    "product_id": "string",
    "promotion_info": "string",
    "region_id": "string",
    "resource_spec_code": "string",
    "resource_type": "string",
    "security_group_id": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio PayForDgcOneKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
