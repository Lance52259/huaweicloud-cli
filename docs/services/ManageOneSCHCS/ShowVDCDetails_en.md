# ShowVDCDetails

Query VDC details by VDC ID,contains quota details.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/vdcs/113f4394-2f54-472f-b03f-aacbd98f9cb4/details"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|300 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/vdcs/{{vdc_id}}/details`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --vdc_id
    required    string    path    VDC ID,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
```

## Examples

```bash
hcloud ManageOneSCHCS ShowVDCDetails --cli-profile=profileName --vdc_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "vdc": {
    "cloud_federation_rate": {},
    "cloud_federation_status": false,
    "create_at": 1686512243000,
    "create_user_id": "dbb178f5193b44149fe0451284865e28",
    "create_user_name": "xxx",
    "description": "",
    "domain_id": "7637e739bd734729b31408120a3c21ea",
    "domain_name": "xxx",
    "ecs_used": 0,
    "enabled": true,
    "enterprise_id": null,
    "enterprise_project_id": null,
    "evs_used": 0,
    "extra": "{\"manager\":\"\",\"phone\":\"\",\"email\":\"\"}",
    "id": "56ed1faf-1d8a-47c2-929e-75c499cdb84f",
    "ldap_id": null,
    "level": 2,
    "mfa_status": "false",
    "name": "xxx",
    "process_id": null,
    "project_count": 0,
    "regions": [
      {
        "action": null,
        "cloud_infras": [
          {
            "available_zones": [
              {
                "az_id": "xxx",
                "cloud_infra_id": "FUSION_CLOUD_cn-global-xxx",
                "extend_param": "{\"cloud_location\":\"localcloud\"}",
                "name": "xxx",
                "quotas": [
                  {
                    "action": null,
                    "resources": [
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "instances"
                      },
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "cores"
                      },
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "ram"
                      },
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "npu_instances"
                      },
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "gpu_instances"
                      },
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "vgpu_instances"
                      },
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "instance_snapshot"
                      }
                    ],
                    "service_id": "ecs"
                  },
                  {
                    "action": null,
                    "resources": [
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "gigabytes"
                      },
                      {
                        "local_limit": -1,
                        "local_used": 0,
                        "other_limit": -1,
                        "other_used": 0,
                        "resource": "volumes"
                      }
                    ],
                    "service_id": "evs"
                  }
                ],
                "status": "normal",
                "type": "KVM"
              }
            ],
            "cloud_infra_id": "FUSION_CLOUD_cn-global-137",
            "name": "OpenStack_cn-global-137",
            "quotas": [
              {
                "action": null,
                "resources": [
                  {
                    "local_limit": -1,
                    "local_used": 0,
                    "other_limit": -1,
                    "other_used": 0,
                    "resource": "vpc"
                  },
                  {
                    "local_limit": -1,
                    "local_used": 0,
                    "other_limit": -1,
                    "other_used": 0,
                    "resource": "publicIp"
                  },
                  {
                    "local_limit": -1,
                    "local_used": 0,
                    "other_limit": -1,
                    "other_used": 0,
                    "resource": "firewall"
                  }
                ],
                "service_id": "vpc"
              },
              {
                "action": null,
                "resources": [
                  {
                    "local_limit": -1,
                    "local_used": 0,
                    "other_limit": -1,
                    "other_used": 0,
                    "resource": "image"
                  }
                ],
                "service_id": "ims"
              },
              {
                "action": null,
                "resources": [
                  {
                    "local_limit": -1,
                    "local_used": 0,
                    "other_limit": -1,
                    "other_used": 0,
                    "resource": "instances"
                  }
                ],
                "service_id": "hw_krds"
              }
            ],
            "status": "normal",
            "type": "FUSION_CLOUD"
          }
        ],
        "name": "{\"zh_cn\":\"xxx\",\"en_us\":\"xxx\"}",
        "region_id": "xxx",
        "status": null,
        "type": "private_cloud"
      }
    ],
    "tag": "vdc",
    "third_type": null,
    "top_vdc_id": "bc7384f9-472f-49f2-8260-a7846b5e6e65",
    "upper_vdc_id": "bc7384f9-472f-49f2-8260-a7846b5e6e65",
    "upper_vdc_name": null,
    "utc_create_at": null
  }
}
```

## Common Error Codes

No built-in error code data for this service.
