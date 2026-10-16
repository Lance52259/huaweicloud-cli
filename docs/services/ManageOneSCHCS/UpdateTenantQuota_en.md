# UpdateTenantQuota

Modify the quota of the default quota unit in the current VDC. Maximum support for modifying 1000 quota indicators.
This API has been discarded. It can be replaced by PUT /rest/vdc/v3.1/quotas.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://accessip:port/rest/vdc/v3.0/quotas"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1000 ms|
|TP99.9 request latency|2000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.0/quotas`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --quotas.vdc_id
    required    string    body    VDC ID that contains 1 to 64 characters.
  --quotas.all_quotas
    optional    string    body    Indicates whether the VDC quota is limited or unlimited. Value 0 indicates that the VDC quota is limited. Value 1 indicates the VDC quota is unlimited. The default value is 0.
  --quotas.cloud_federation_rate
    optional    string    body    Indicates the upper limit of the total fee for the cloud federation in the VDC.
  --quotas.enterprise_detail.domain
    optional    string    body    Indicates the HUAWEI CLOUD domain name that contains 0 to 255 characters.
  --quotas.enterprise_detail.domainId
    optional    string    body    Indicates the HUAWEI CLOUD domain ID that contains 0 to 36 characters.
  --quotas.enterprise_detail.identityProviderDesc
    optional    string    body    Indicates the cloud federation description that contains 0 to 255 characters.
  --quotas.enterprise_detail.identityProviderId
    optional    string    body    Indicates the cloud federation name that contains 0 to 255 characters.
  --quotas.enterprise_detail.type
    optional    string    body    Indicates the HUAWEI CLOUD type that contains 0 to 36 characters.
  --quotas.enterprise_detail.url
    optional    string    body    Indicates the HUAWEI CLOUD URL that contains 0 to 2048 characters.
  --quotas.enterprise_detail.userName
    optional    string    body    Indicates the HUAWEI CLOUD user that contains 0 to 64 characters.
  --quotas.enterprise_id
    optional    string    body    Indicates a HUAWEI CLOUD account that contains 0 to 36 characters.
  --quotas.regions.[N].action
    optional    string    body    Service operations. The value can be bind, unbind, or modify, which can contain 1 to 32 characters.
  --quotas.regions.[N].cloud_infras.[N].available_zones.[N].az_id
    optional    string    body    available zone ID.
  --quotas.regions.[N].cloud_infras.[N].available_zones.[N].cloud_infra_id
    optional    string    body    Cloud infrastructure id.
  --quotas.regions.[N].cloud_infras.[N].available_zones.[N].extend_param
    optional    string    body    Exend parameters, which can contain 1 to 255 characters.
  --quotas.regions.[N].cloud_infras.[N].available_zones.[N].name
    optional    string    body    available zone name.
  --quotas.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].action
    optional    string    body    Service operations. The value can be bind, unbind, or modify.
  --quotas.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].local_limit
    optional    number    body    Upper limit of the current-level quota. The value ranges from -1 to 2147483647. Value -1 indicates unlimited quotas.
  --quotas.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].local_used
    optional    number    body    Usage of the current-level quota. The value ranges from 0 to 2147483647.
  --quotas.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].max
    optional    integer    body    Maximum allowed.
  --quotas.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].min
    optional    integer    body    Minimum allowed.
  --quotas.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].other_limit
    optional    number    body    Upper limit of the lower-level quota. The value ranges from -1 to 2147483647.Value -1 indicates unlimited quotas.
  --quotas.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].other_used
    optional    number    body    Usage of the lower-level quota. The value ranges from 0 to 2147483647.
  --quotas.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].resource
    optional    string    body    resource ID
  --quotas.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].service_id
    optional    string    body    quota service ID.
  --quotas.regions.[N].cloud_infras.[N].available_zones.[N].status
    optional    string    body    AZ status. The value can be normal or abnormal.
  --quotas.regions.[N].cloud_infras.[N].available_zones.[N].type
    optional    string    body    AZ type, which can contain 1 to 512 characters.
  --quotas.regions.[N].cloud_infras.[N].cloud_infra_id
    optional    string    body    Cloud infrastructure id.
  --quotas.regions.[N].cloud_infras.[N].clusters.[N].cluster_id
    optional    string    body    cluster ID.
  --quotas.regions.[N].cloud_infras.[N].clusters.[N].cluster_name
    optional    string    body    cluster name.
  --quotas.regions.[N].cloud_infras.[N].name
    optional    string    body    cloud infrastructure name, which can contain 1 to 512 characters.
  --quotas.regions.[N].cloud_infras.[N].quotas.[N].action
    optional    string    body    Service operations. The value can be bind, unbind, or modify.
  --quotas.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].local_limit
    optional    number    body    Upper limit of the current-level quota. The value ranges from -1 to 2147483647. Value -1 indicates unlimited quotas.
  --quotas.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].local_used
    optional    number    body    Usage of the current-level quota. The value ranges from 0 to 2147483647.
  --quotas.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].max
    optional    integer    body    Maximum allowed.
  --quotas.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].min
    optional    integer    body    Minimum allowed.
  --quotas.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].other_limit
    optional    number    body    Upper limit of the lower-level quota. The value ranges from -1 to 2147483647.Value -1 indicates unlimited quotas.
  --quotas.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].other_used
    optional    number    body    Usage of the lower-level quota. The value ranges from 0 to 2147483647.
  --quotas.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].resource
    optional    string    body    resource ID
  --quotas.regions.[N].cloud_infras.[N].quotas.[N].service_id
    optional    string    body    quota service ID.
  --quotas.regions.[N].cloud_infras.[N].status
    optional    string    body    Cloud infrastructure status. The value can be normal or abnormal.
  --quotas.regions.[N].cloud_infras.[N].type
    optional    string    body    cloud infrastructure type.
  --quotas.regions.[N].name
    optional    string    body    region name.
  --quotas.regions.[N].region_id
    optional    string    body    Region ID. A string of 1 to 32 characters that contain digits, letters, and hyphens (-).This parameter is mandatory.
  --quotas.regions.[N].status
    optional    string    body    Region status.for example, normal. This parameter is read-only and contains 1 to 512 characters.
  --quotas.regions.[N].type
    optional    string    body    Region type. The value can be private_cloud or public_cloud, which can contain 1 to 512 characters.
  --quotas.status
    optional    boolean    body    Indicates whether to enable cloud federation. Value true indicates that the cloud federation is to be enabled. Value false indicates that the cloud federation is not to be enabled.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateTenantQuota --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateTenantQuota --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "quotas": {
      "all_quotas": "value",
      "cloud_federation_rate": "value",
      "enterprise_detail": {
        "domain": "value",
        "domainId": "value",
        "identityProviderDesc": "value",
        "identityProviderId": "value",
        "type": "value",
        "url": "value",
        "userName": "value"
      },
      "enterprise_id": "value",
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
      ],
      "status": true,
      "vdc_id": "value"
    }
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateTenantQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
