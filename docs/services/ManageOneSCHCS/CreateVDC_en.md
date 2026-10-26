# CreateVDC

REST API for creating level-1 to level-5 VDCs(create_at, domain_description, is_domain, regions, enabled, extra are not supported in the response body).
This API has been discarded. It can be replaced by POST /rest/vdc/v3.1/vdcs.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://ip:port/rest/vdc/v3.0/vdcs"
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
- Request: `POST /rest/vdc/v3.0/vdcs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --vdc.default_project
    required    string    body    Indicates whether to create the default resource space. Value 0 indicates that the default resource space is not to be created. Value 1 indicates that it is to be created. If this parameter is set to 1, the default_project_name parameter is mandatory.
  --vdc.description
    required    string    body    Description information. A string of 0 to 255 characters that cannot contain angle brackets
  --vdc.name
    required    string    body    Indicates the VDC name. The value of this parameter can contain 1 to 64 characters, and cannot start with a digit, op_, or shadow_. Only letters (case-insensitive), digits, and underscores (_) are allowed.
  --vdc.upper_vdc_id
    required    string    body    Upper VDC id,A string of 1 to 36 characters that contain digits, letters, and hyphens (-).
  --vdc.all_quotas
    optional    string    body    Indicates whether the VDC quota is limited or unlimited. Value 0 indicates that the VDC quota is limited. Value 1 indicates the VDC quota is unlimited. The default value is 0.
  --vdc.cloud_federation_rate
    optional    string    body    Indicates the upper limit of the total fee for the cloud federation in the VDC.
  --vdc.default_project_name
    optional    string    body    Resource set name, which can contain 1 to 64 characters. It starts with the region_id value and contains only letters, digits, hyphens (-), underscores (_), and round brackets.
  --vdc.enterprise_detail.domain
    optional    string    body    Indicates the HUAWEI CLOUD domain name that contains 0 to 255 characters.
  --vdc.enterprise_detail.domainId
    optional    string    body    Indicates the HUAWEI CLOUD domain ID that contains 0 to 36 characters.
  --vdc.enterprise_detail.identityProviderDesc
    optional    string    body    Indicates the cloud federation description that contains 0 to 255 characters.
  --vdc.enterprise_detail.identityProviderId
    optional    string    body    Indicates the cloud federation name that contains 0 to 255 characters.
  --vdc.enterprise_detail.type
    optional    string    body    Indicates the HUAWEI CLOUD type that contains 0 to 36 characters.
  --vdc.enterprise_detail.url
    optional    string    body    Indicates the HUAWEI CLOUD URL that contains 0 to 2048 characters.
  --vdc.enterprise_detail.userName
    optional    string    body    Indicates the HUAWEI CLOUD user that contains 0 to 64 characters.
  --vdc.enterprise_id
    optional    string    body    Indicates a HUAWEI CLOUD account that contains 0 to 36 characters.
  --vdc.extra
    optional    string    body    Expansion information.
  --vdc.ldap_id
    optional    string    body    AD ID,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --vdc.mfa_status
    optional    boolean    body    Indicates Whether the user under the tenant has enabled two-factor authentication, false is not enabled by default.
  --vdc.processes.process_id
    optional    string    body    Indicates the approval process ID, which can contain 1 to 36 characters.
  --vdc.processes.status
    optional    string    body    Indicates the association operation. The value can be add, modify, or delete.
  --vdc.regions.[N].action
    optional    string    body    Service operations. The value can be bind, unbind, or modify, which can contain 1 to 32 characters.
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].az_id
    optional    string    body    available zone ID.
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].cloud_infra_id
    optional    string    body    Cloud infrastructure id.
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].extend_param
    optional    string    body    Exend parameters, which can contain 1 to 255 characters.
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].name
    optional    string    body    available zone name.
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].action
    optional    string    body    Service operations. The value can be bind, unbind, or modify.
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].local_limit
    optional    number    body    Upper limit of the current-level quota. The value ranges from -1 to 2147483647. Value -1 indicates unlimited quotas.
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].local_used
    optional    number    body    Usage of the current-level quota. The value ranges from 0 to 2147483647.
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].max
    optional    integer    body    Maximum allowed.
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].min
    optional    integer    body    Minimum allowed.
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].other_limit
    optional    number    body    Upper limit of the lower-level quota. The value ranges from -1 to 2147483647.Value -1 indicates unlimited quotas.
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].other_used
    optional    number    body    Usage of the lower-level quota. The value ranges from 0 to 2147483647.
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].resources.[N].resource
    optional    string    body    resource ID
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].quotas.[N].service_id
    optional    string    body    quota service ID.
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].status
    optional    string    body    AZ status. The value can be normal or abnormal.
  --vdc.regions.[N].cloud_infras.[N].available_zones.[N].type
    optional    string    body    AZ type, which can contain 1 to 512 characters.
  --vdc.regions.[N].cloud_infras.[N].cloud_infra_id
    optional    string    body    Cloud infrastructure id.
  --vdc.regions.[N].cloud_infras.[N].clusters.[N].cluster_id
    optional    string    body    cluster ID.
  --vdc.regions.[N].cloud_infras.[N].clusters.[N].cluster_name
    optional    string    body    cluster name.
  --vdc.regions.[N].cloud_infras.[N].name
    optional    string    body    cloud infrastructure name, which can contain 1 to 512 characters.
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].action
    optional    string    body    Service operations. The value can be bind, unbind, or modify.
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].local_limit
    optional    number    body    Upper limit of the current-level quota. The value ranges from -1 to 2147483647. Value -1 indicates unlimited quotas.
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].local_used
    optional    number    body    Usage of the current-level quota. The value ranges from 0 to 2147483647.
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].max
    optional    integer    body    Maximum allowed.
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].min
    optional    integer    body    Minimum allowed.
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].other_limit
    optional    number    body    Upper limit of the lower-level quota. The value ranges from -1 to 2147483647.Value -1 indicates unlimited quotas.
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].other_used
    optional    number    body    Usage of the lower-level quota. The value ranges from 0 to 2147483647.
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].resources.[N].resource
    optional    string    body    resource ID
  --vdc.regions.[N].cloud_infras.[N].quotas.[N].service_id
    optional    string    body    quota service ID.
  --vdc.regions.[N].cloud_infras.[N].status
    optional    string    body    Cloud infrastructure status. The value can be normal or abnormal.
  --vdc.regions.[N].cloud_infras.[N].type
    optional    string    body    cloud infrastructure type.
  --vdc.regions.[N].name
    optional    string    body    region name.
  --vdc.regions.[N].region_id
    optional    string    body    Region ID. A string of 1 to 32 characters that contain digits, letters, and hyphens (-).This parameter is mandatory.
  --vdc.regions.[N].status
    optional    string    body    Region status.for example, normal. This parameter is read-only and contains 1 to 512 characters.
  --vdc.regions.[N].type
    optional    string    body    Region type. The value can be private_cloud or public_cloud, which can contain 1 to 512 characters.
  --vdc.status
    optional    boolean    body    Indicates whether to enable cloud federation. Value true indicates that the cloud federation is to be enabled. Value false indicates that the cloud federation is not to be enabled.
  --vdc.tag
    optional    string    body    Tenant type.The parameter is deprecated.
  --vdc.third_type
    optional    string    body    Docking type, 1 represents SAML server, 2 represents LDAP server.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateVDC --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateVDC --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "vdc": {
      "all_quotas": "value",
      "cloud_federation_rate": "value",
      "default_project": "value",
      "default_project_name": "value",
      "description": "value",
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
      "extra": "value",
      "ldap_id": "value",
      "mfa_status": true,
      "name": "value",
      "processes": {
        "process_id": "value",
        "status": "value"
      },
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
      "tag": "value",
      "third_type": "value",
      "upper_vdc_id": "value"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateVDC --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "vdc": {
    "createTime": 0,
    "default_project": "0",
    "description": "create VDC test",
    "domain_id": "3eab45118743438db56895230d1b9941",
    "id": "d75bb43d-64b6-4924-af0e-6c002d2ad170",
    "level": 1,
    "name": "vdc_test",
    "upper_vdc_id": "0"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
