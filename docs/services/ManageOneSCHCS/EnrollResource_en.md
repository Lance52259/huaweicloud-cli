# EnrollResource

Manage resources.

The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxx" -H 'Content-Type:application/json;charset=utf8' -X POST -d'{json}' https://accessip:port/rest/resource-lifecycle/v3.0/incorporate-manage
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/resource-lifecycle/v3.0/incorporate-manage`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resources.apply_time
    required    string    body    Indicates the time when the resource operation is performed.
  --resources.product_id
    required    string    body    Indicates the product ID.
  --resources.project_id
    required    string    body    Indicates the Resource Set ID.
  --resources.region_id
    required    string    body    Indicates the region ID.
  --resources.resource_id
    required    string    body    Indicates the resource ID.
  --resources.resource_name
    required    string    body    Indicates the resource name.
  --resources.resource_type
    required    string    body    Indicates the resource type.
  --resources.tenancy
    required    string    body    Indicates the resource expiration time.
  --resources.user_id
    required    string    body    Indicates the ID of the user who performs operations on the resource.
  --operate_type
    optional    string    body    Indicates the type of an operation on a resource. Value delete indicates a deletion operation.
  --quotas
    optional    string    body    Indicates the quotas information. Parameter format:project_id:Resource Space ID available_zone:partition resource:unit used:total number service_id:service ID.
  --resources.az_id
    optional    string    body    Indicates the available zone ID.
  --resources.cloud_infra_id
    optional    string    body    Indicates the resource pool ID.The ID can contain a maximum of 64 characters.
  --resources.extend_params
    optional    string    body    Indicates the spreading parameter, {"server_id":"XXX"}.
  --resources.params
    optional    string    body    Indicates a resource flavor. The parameters come from the order.
```

## Examples

1. Run `hcloud ManageOneSCHCS EnrollResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS EnrollResource --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "operate_type": "value",
    "quotas": "value",
    "resources": {
      "apply_time": "value",
      "az_id": "value",
      "cloud_infra_id": "value",
      "extend_params": "value",
      "params": "value",
      "product_id": "value",
      "project_id": "value",
      "region_id": "value",
      "resource_id": "value",
      "resource_name": "value",
      "resource_type": "value",
      "tenancy": "value",
      "user_id": "value"
    }
  }
}
```

```bash
hcloud ManageOneSCHCS EnrollResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
