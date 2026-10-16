# ListControlPoints

Query process control point list

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/process/v3.0/process-control-point`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --business_id
    optional    string    query    Business ID
  --code
    optional    string    query    Code
  --control_catalog
    optional    string    query    Catalogue
  --domain_id
    optional    string    query    Domain ID. Specifies the domain ID to be queried. This parameter is valid only when the platform is used.
  --limit
    optional    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 50. The default value is 10.
  --match_type
    optional    string    query    Match type, The value is optimums. If there is no product-level control point, the service-level control point is returned.
  --name
    optional    string    query    Indicates the name of the process control point that you search for.
  --only_valid
    optional    boolean    query    Only valid data. The association object is filled only when the approval process is associated.
  --platform
    optional    string    query    Scope type. This parameter is valid only when APIs are invoked internally and is used for domain-based data query.
  --region_id
    optional    string    query    Region ID
  --service_type
    optional    string    query    Service type
  --start
    optional    string    query    Indicates the start value for a pagination query. The value ranges from 0 to 1000000.The default value is 0.
  --vdc_id
    optional    string    query    VDC ID. Specifies the ID of the vdc to be queried. This parameter is valid only when the platform is used.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListControlPoints --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListControlPoints --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "business_id": "value",
    "code": "value",
    "control_catalog": "value",
    "domain_id": "value",
    "limit": "value",
    "match_type": "value",
    "name": "value",
    "only_valid": true,
    "platform": "value",
    "region_id": "value",
    "service_type": "value",
    "start": "value",
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListControlPoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "process_control_points": [
    {
      "business_id": "xxxx",
      "code": "apply_ecs",
      "control_catalog": "Service Application",
      "id": "xxx",
      "name": "{\"zh_cn\":\"Apply ECS\",\"en_us\":\"Apply ECS\"}",
      "region_id": "xxxx",
      "relationship": {
        "business_id": "xxxx",
        "create_time": 189223312113100,
        "creator_id": "xxxx",
        "description": "xxxxx",
        "domain_id": "xxxx",
        "id": "xxxxxxxxxx",
        "modified_by": "xxxx",
        "modify_time": 189223312113100,
        "platform": "tenant",
        "priority": 100,
        "process_id": "xxxx",
        "process_name": "xxxx",
        "status": "enabled",
        "vdc_id": "xxxxx"
      },
      "scopes": [],
      "service_type": "ecs",
      "status": "enabled",
      "tenant_config": true,
      "visibility": "all"
    },
    {
      "business_id": "xxxxxxxx",
      "code": "apply_ecs",
      "control_catalog": "Service Application",
      "id": "xxx",
      "name": "{\"zh_cn\":\"Apply ECS\",\"en_us\":\"Apply ECS\"}",
      "region_id": "xxxxxxxx",
      "relationship": null,
      "scopes": [],
      "service_type": "ecs",
      "status": "disabled",
      "tenant_config": true,
      "visibility": "partially"
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
