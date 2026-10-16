# UpdateProjectQuota

This API is used to change quotas of resource spaces that belong to tenants of the interconnection configuration type. Maximum support for modifying 1000 quota indicators.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.1/projects/01433a32c74a454991aa847eb902c045/quotas"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.1/projects/{{project_id}}/quotas`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --project.regions.[N].action
    optional    string    body    Service operations. The value can be bind, unbind, or modify, which can contain 1 to 32 characters.
  --project.regions.[N].cloud_infras.[N].available_zones.[N].az_id
    optional    string    body    available zone ID.
  --project.regions.[N].cloud_infras.[N].available_zones.[N].cloud_infra_id
    optional    string    body    Cloud infrastructure id.
  --project.regions.[N].cloud_infras.[N].available_zones.[N].extend_param
    optional    string    body    Exend parameters, which can contain 1 to 255 characters.
  --project.regions.[N].cloud_infras.[N].available_zones.[N].name
    optional    string    body    available zone name.
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].action
    optional    string    body    Service operations. The value can be bind, unbind, or modify.
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].local_limit
    optional    number    body    Upper limit of the current-level quota. The value ranges from -1 to 2147483647. Value -1 indicates unlimited quotas.
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].local_used
    optional    number    body    Usage of the current-level quota. The value ranges from 0 to 2147483647.
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].max
    optional    integer    body    Maximum allowed.
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].min
    optional    integer    body    Minimum allowed.
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].other_limit
    optional    number    body    Upper limit of the lower-level quota. The value ranges from -1 to 2147483647.Value -1 indicates unlimited quotas.
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].other_used
    optional    number    body    Usage of the lower-level quota. The value ranges from 0 to 2147483647.
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].resource
    optional    string    body    resource ID
  --project.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].service_id
    optional    string    body    quota service ID.
  --project.regions.[N].cloud_infras.[N].available_zones.[N].status
    optional    string    body    AZ status. The value can be normal or abnormal.
  --project.regions.[N].cloud_infras.[N].available_zones.[N].type
    optional    string    body    AZ type, which can contain 1 to 512 characters.
  --project.regions.[N].cloud_infras.[N].cloud_infra_id
    optional    string    body    Cloud infrastructure id.
  --project.regions.[N].cloud_infras.[N].clusters.[N].cluster_id
    optional    string    body    cluster ID.
  --project.regions.[N].cloud_infras.[N].clusters.[N].cluster_name
    optional    string    body    cluster name.
  --project.regions.[N].cloud_infras.[N].name
    optional    string    body    cloud infrastructure name, which can contain 1 to 512 characters.
  --project.regions.[N].cloud_infras.[N].quotas.[N].action
    optional    string    body    Service operations. The value can be bind, unbind, or modify.
  --project.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].local_limit
    optional    number    body    Upper limit of the current-level quota. The value ranges from -1 to 2147483647. Value -1 indicates unlimited quotas.
  --project.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].local_used
    optional    number    body    Usage of the current-level quota. The value ranges from 0 to 2147483647.
  --project.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].max
    optional    integer    body    Maximum allowed.
  --project.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].min
    optional    integer    body    Minimum allowed.
  --project.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].other_limit
    optional    number    body    Upper limit of the lower-level quota. The value ranges from -1 to 2147483647.Value -1 indicates unlimited quotas.
  --project.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].other_used
    optional    number    body    Usage of the lower-level quota. The value ranges from 0 to 2147483647.
  --project.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].resource
    optional    string    body    resource ID
  --project.regions.[N].cloud_infras.[N].quotas.[N].service_id
    optional    string    body    quota service ID.
  --project.regions.[N].cloud_infras.[N].status
    optional    string    body    Cloud infrastructure status. The value can be normal or abnormal.
  --project.regions.[N].cloud_infras.[N].type
    optional    string    body    cloud infrastructure type.
  --project.regions.[N].name
    optional    string    body    region name.
  --project.regions.[N].region_id
    optional    string    body    Region ID. A string of 1 to 32 characters that contain digits, letters, and hyphens (-).This parameter is mandatory.
  --project.regions.[N].status
    optional    string    body    Region status.for example, normal. This parameter is read-only and contains 1 to 512 characters.
  --project.regions.[N].type
    optional    string    body    Region type. The value can be private_cloud or public_cloud, which can contain 1 to 512 characters.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateProjectQuota --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateProjectQuota --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "project": {
      "regions": [
        {
          "action": "value",
          "cloud_infras": [
            {
              "available_zones": [
                {
                  "az_id": "value",
                  "cloud_infra_id": "value",
                  "extend_param": "value",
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
              "cloud_infra_id": "value",
              "clusters": [
                {
                  "cluster_id": "value",
                  "cluster_name": "value"
                }
              ],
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
          "name": "value",
          "region_id": "value",
          "status": "value",
          "type": "value"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateProjectQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
