# CreateProject

'This API is used to create a resource space in a specified tenant.'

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
- Request: `POST /rest/vdc/v3.1/projects`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project.name
    required    string    body    Resource set name, which can contain 1 to 64 characters. It starts with the region_id value and contains only letters (case-insensitive), digits, hyphens (-), underscores (_), and round brackets.
  --project.tenant_id
    required    string    body    Indicates the VDC ID that contains 1 to 36 characters.
  --project.attachment_id
    optional    string    body    Attachment ID that contains 0 to 36 characters.The parameter is deprecated.
  --project.contract_number
    optional    string    body    Contract number that contains 0 to 50 characters. Angle brackets (<>) are not allowed.The parameter is deprecated.
  --project.description
    optional    string    body    Indicates the resource space description, which can contain a maximum of 255 characters. Angle brackets (<>) are not allowed.
  --project.display_name
    optional    string    body    Indicates the resource space alias. Angle brackets (<>) are not allowed that contains 0 to 64 characters.
  --project.group_id
    optional    string    body    Group ID.
  --project.is_bind_external_network
    optional    boolean    body    Indicates whether to bind the external network assigned under the tenant, Value true indicates bind. Value false indicates not bind.
  --project.is_shared
    optional    string    body    Indicates whether the VPC can be shared. Value true indicates that it can be shared. Value false indicates that it cannot be shared. If Support Shared VPC is set to Yes, users with resource space authorization can use the VPC and subnets created by the administrator in the resource space. Users in different VDCs can access the same VPC to share network resources, which facilitates management and monitoring.
  --project.is_support_hws_service
    optional    boolean    body    Indicates whether this resource space supports advanced services. If it does, set this parameter to true. Otherwise, set it to false.
  --project.owner_id
    optional    string    body    owner ID that contains 0 to 32 characters.The parameter is deprecated.
  --project.real_iam_name
    optional    string    body    Name of the resource space stored on IAM.The parameter is deprecated.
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
  --project.vrm_project_id
    optional    integer    body    VRM project ID that contains 1 to 36 characters.The parameter is deprecated.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateProject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateProject --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "project": {
      "attachment_id": "value",
      "contract_number": "value",
      "description": "value",
      "display_name": "value",
      "group_id": "value",
      "is_bind_external_network": true,
      "is_shared": "value",
      "is_support_hws_service": true,
      "name": "value",
      "owner_id": "value",
      "real_iam_name": "value",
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
      "tenant_id": "value",
      "vrm_project_id": 1
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "project": {
    "id": "xxx"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
