# ModifyTenantRegion

Changing Regions and Resource Pools Supported by a VDC.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://accessip:port/rest/vdc/v3.1/vdcs/{vdc_id}/regions"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|2500 ms|
|TP99.9 request latency|5000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.1/vdcs/{{vdc_id}}/regions`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --vdc_id
    required    string    path    VDC ID.
  --clusters.[N].action
    optional    string    body    Cluster operations. The value can be bind, unbind.
  --clusters.[N].cluster_id
    optional    string    body    Cluster ID. A string of 1 to 32 characters that contain digits, letters, and hyphens (-).
  --clusters.[N].inherit
    optional    boolean    body    Whether to disassociate clusters of a lower-level VDC. This parameter is valid only when action is set to unbind.
  --regions.[N].action
    optional    string    body    Region operations. The value can be bind, unbind, or modify.
  --regions.[N].cloud_infras.[N].action
    optional    string    body    Resource pool operations. The value can be bind, unbind, or modify.
  --regions.[N].cloud_infras.[N].available_zones.[N].action
    optional    string    body    Available zone operations. The value can be bind, unbind, or modify.
  --regions.[N].cloud_infras.[N].available_zones.[N].az_id
    optional    string    body    available zone ID.
  --regions.[N].cloud_infras.[N].available_zones.[N].cloud_infra_id
    optional    string    body    Cloud infrastructure id.
  --regions.[N].cloud_infras.[N].available_zones.[N].extend_param
    optional    string    body    Indicates an extended parameter. The value can contain 1 to 255characters. This parameter is read-only.
  --regions.[N].cloud_infras.[N].available_zones.[N].inherit
    optional    boolean    body    Whether to disassociate the AZ of the lower-level VDC. This parameter is valid only when action is set to unbind.
  --regions.[N].cloud_infras.[N].available_zones.[N].name
    optional    string    body    available zone name.
  --regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].action
    optional    string    body    Service operations. The value can be bind, unbind, or modify.
  --regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].local_limit
    optional    number    body    Upper limit of the current-level quota. The value ranges from -1 to 2147483647. Value -1 indicates unlimited quotas.
  --regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].local_used
    optional    number    body    Usage of the current-level quota. The value ranges from 0 to 2147483647.
  --regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].max
    optional    integer    body    Maximum allowed.
  --regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].min
    optional    integer    body    Minimum allowed.
  --regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].other_limit
    optional    number    body    Upper limit of the lower-level quota. The value ranges from -1 to 2147483647.Value -1 indicates unlimited quotas.
  --regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].other_used
    optional    number    body    Usage of the lower-level quota. The value ranges from 0 to 2147483647.
  --regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].resource
    optional    string    body    resource ID
  --regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].service_id
    optional    string    body    quota service ID.
  --regions.[N].cloud_infras.[N].available_zones.[N].status
    optional    string    body    AZ status. The value can be normal or abnormal.
  --regions.[N].cloud_infras.[N].cloud_infra_id
    optional    string    body    Cloud infrastructure id.
  --regions.[N].cloud_infras.[N].inherit
    optional    boolean    body    Whether to disassociate the resource pool of the lower-level VDC. This parameter is valid only when action is set to unbind.
  --regions.[N].cloud_infras.[N].name
    optional    string    body    Indicates the name of a resource pool. The value can contain 1 to 512 characters. This parameter is read-only.
  --regions.[N].cloud_infras.[N].quotas.[N].action
    optional    string    body    Service operations. The value can be bind, unbind, or modify.
  --regions.[N].cloud_infras.[N].quotas.[N].resources.[N].local_limit
    optional    number    body    Upper limit of the current-level quota. The value ranges from -1 to 2147483647. Value -1 indicates unlimited quotas.
  --regions.[N].cloud_infras.[N].quotas.[N].resources.[N].local_used
    optional    number    body    Usage of the current-level quota. The value ranges from 0 to 2147483647.
  --regions.[N].cloud_infras.[N].quotas.[N].resources.[N].max
    optional    integer    body    Maximum allowed.
  --regions.[N].cloud_infras.[N].quotas.[N].resources.[N].min
    optional    integer    body    Minimum allowed.
  --regions.[N].cloud_infras.[N].quotas.[N].resources.[N].other_limit
    optional    number    body    Upper limit of the lower-level quota. The value ranges from -1 to 2147483647.Value -1 indicates unlimited quotas.
  --regions.[N].cloud_infras.[N].quotas.[N].resources.[N].other_used
    optional    number    body    Usage of the lower-level quota. The value ranges from 0 to 2147483647.
  --regions.[N].cloud_infras.[N].quotas.[N].resources.[N].resource
    optional    string    body    resource ID
  --regions.[N].cloud_infras.[N].quotas.[N].service_id
    optional    string    body    quota service ID.
  --regions.[N].cloud_infras.[N].status
    optional    string    body    Cloud infrastructure status. The value can be normal or abnormal.
  --regions.[N].cloud_infras.[N].type
    optional    string    body    cloud infrastructure type.
  --regions.[N].deleted
    optional    boolean    body    Indicates whether to delete peer synchronization data when the HCS cloud federation is unbound from a region.
  --regions.[N].inherit
    optional    boolean    body    Whether to disassociate the region of the lower-level VDC. This parameter is valid only when action is set to unbind.
  --regions.[N].name
    optional    string    body    region name.
  --regions.[N].region_id
    optional    string    body    Region ID. A string of 1 to 32 characters that contain digits, letters, and hyphens (-).
  --regions.[N].type
    optional    string    body    Region type. The value can be private_cloud or public_cloud.
```

## Examples

1. Run `hcloud ManageOneSCHCS ModifyTenantRegion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyTenantRegion --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "clusters": [
      {
        "action": "value",
        "cluster_id": "value",
        "inherit": true
      }
    ],
    "regions": [
      {
        "action": "value",
        "cloud_infras": [
          {
            "action": "value",
            "available_zones": [
              {
                "action": "value",
                "az_id": "value",
                "cloud_infra_id": "value",
                "extend_param": "value",
                "inherit": true,
                "name": "value",
                "quotas": [
                  {
                    "action": "value",
                    "resources": [
                      {
                        "local_limit": 1,
                        "local_used": 1,
                        "max": 1,
                        "min": 1,
                        "other_limit": 1,
                        "other_used": 1,
                        "resource": "value"
                      }
                    ],
                    "service_id": "value"
                  }
                ],
                "status": "value"
              }
            ],
            "cloud_infra_id": "value",
            "inherit": true,
            "name": "value",
            "quotas": [
              {
                "action": "value",
                "resources": [
                  {
                    "local_limit": 1,
                    "local_used": 1,
                    "max": 1,
                    "min": 1,
                    "other_limit": 1,
                    "other_used": 1,
                    "resource": "value"
                  }
                ],
                "service_id": "value"
              }
            ],
            "status": "value",
            "type": "value"
          }
        ],
        "deleted": true,
        "inherit": true,
        "name": "value",
        "region_id": "value",
        "type": "value"
      }
    ]
  },
  "path": {
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyTenantRegion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
