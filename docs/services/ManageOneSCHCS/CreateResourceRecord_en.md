# CreateResourceRecord

Add resource operation records.

The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxxxx" -H 'Content-Type:application/json;charset=utf8' -X POST -d'{json}' https://accessip:port/rest/resource-lifecycle/v3.0/records/resource
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/resource-lifecycle/v3.0/records/resource`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resources.[N].az_id
    optional    string    body    Indicates the available zone ID.
  --resources.[N].cloud_infra_id
    optional    string    body    Indicates the resource pool ID.The ID can contain a maximum of 64 characters.
  --resources.[N].cloud_resource_type
    optional    string    body    Cloud Resource Type.
  --resources.[N].create_order_no
    optional    string    body    Indicates the create orderno.
  --resources.[N].create_user_id
    optional    string    body    Indicates the create user id.
  --resources.[N].delete_order_no
    optional    string    body    Indicates the delete order no.
  --resources.[N].domain_id
    optional    string    body    Domanin id.
  --resources.[N].extend_params
    optional    string    body    Indicates the spreading parameter.
  --resources.[N].operate_time
    optional    string    body    Indicates the time when the resource operation is performed.
  --resources.[N].operate_type
    optional    string    body    Indicates the type of an operation on a resource.
  --resources.[N].operator_id
    optional    string    body    Indicates the ID of the user who performs operations on the resource.
  --resources.[N].order_id
    optional    string    body    Indicates the order ID.
  --resources.[N].order_type
    optional    string    body    Indicates the type of an operation on a order.
  --resources.[N].product_id
    optional    string    body    Indicates the product ID.
  --resources.[N].project_id
    optional    string    body    Indicates the project ID.
  --resources.[N].quota
    optional    string    body    Indicates the quota.
  --resources.[N].region_id
    optional    string    body    Indicates the region ID.
  --resources.[N].resource_id
    optional    string    body    Indicates the resource ID.
  --resources.[N].resource_name
    optional    string    body    Indicates the resource name.
  --resources.[N].resource_orgin
    optional    string    body    Indicates the resource source.
  --resources.[N].resource_owner
    optional    string    body    Indicates the ID of the resource owner.
  --resources.[N].resource_specification
    optional    string    body    Indicates a resource flavor.
  --resources.[N].resource_subset_id
    optional    string    body    Indicates the enterprise project id.
  --resources.[N].resource_type
    optional    string    body    Indicates the resource type.
  --resources.[N].tenancy
    optional    string    body    Indicates the resource expiration time.
  --resources.[N].vdc_id
    optional    string    body    Indicates the vdc id.
```

## Examples

1. Run `hcloud ManageOneSCHCS CreateResourceRecord --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateResourceRecord --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "resources": [
      {
        "az_id": "value",
        "cloud_infra_id": "value",
        "cloud_resource_type": "value",
        "create_order_no": "value",
        "create_user_id": "value",
        "delete_order_no": "value",
        "domain_id": "value",
        "extend_params": "value",
        "operate_time": "value",
        "operate_type": "value",
        "operator_id": "value",
        "order_id": "value",
        "order_type": "value",
        "product_id": "value",
        "project_id": "value",
        "quota": "value",
        "region_id": "value",
        "resource_id": "value",
        "resource_name": "value",
        "resource_orgin": "value",
        "resource_owner": "value",
        "resource_specification": "value",
        "resource_subset_id": "value",
        "resource_type": "value",
        "tenancy": "value",
        "vdc_id": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS CreateResourceRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
