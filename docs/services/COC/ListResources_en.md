# ListResources

Query all resources of the user.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/resources`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    required    integer    query    The number of entries displayed per page in pagination query
  --provider
    required    string    query    Cloud Service Name
  --type
    required    string    query    Resource type
  --agent_state
    optional    string    query    Agent status
  --application_id
    optional    string    query    Application ID under cloud resources
  --az_id
    optional    string    query    Availability Zone ID
  --cce_cluster_id
    optional    string    query    CCE cluster ID
  --charging_mode
    optional    string    query    ECS billing type
  --component_id
    optional    string    query    Cloud Resource Component ID
  --create_since
    optional    string    query    The start date in the creation time, referencing the ISO8601 standard format
  --create_until
    optional    string    query    The end date in the creation time, referenced to the ISO8601 standard format
  --direction
    optional    string    query    Sorting
  --enterprise_project_id
    optional    string    query    enterprise project id
  --ep_id
    optional    string    query    Enterprise project ID
  --flavor_name
    optional    string    query    Specifies the cloud resource specification name
  --group_id
    optional    string    query    Group ID under cloud resources
  --image_name
    optional    string    query    Image name, fuzzy match
  --ip
    optional    string    query    Cloud Resource IP
  --ip_list
    optional    array<string>    query    ip list
  --ip_type
    optional    string    query    ip type
  --is_collected
    optional    boolean    query    collected
  --is_delegated
    optional    boolean    query    delegated
  --marker
    optional    string    query    Pagination parameters, using the marker information returned from the previous request as input, retrieve the current page
  --name
    optional    string    query    Cloud Resource Name
  --offset
    optional    string    query    Pagination query offset, indicating the query starts from this offset
  --operable
    optional    string    query    Whether user-defined resources can be operational instances
  --order_field
    optional    string    query    Sort and display resources based on the sorting field
  --os_type
    optional    string    query    os type
  --project_id
    optional    string    query    project id
  --region_id
    optional    string    query    region id
  --resource_id_list
    optional    array<string>    query    Resource ID list
  --show_associated_groups
    optional    string    query    Display Associated Applications
  --status
    optional    string    query    Cloud Resource Status
  --tag
    optional    string    query    Cloud Resource Tags
  --tag_key
    optional    string    query    Cloud resource label key
  --vpc_id
    optional    string    query    The virtual private cloud (referred to as VPC) to which the cloud resource to be created belongs requires specifying the ID of an already created VPC in UUID format
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "agent_state": "value",
    "application_id": "value",
    "az_id": "value",
    "cce_cluster_id": "value",
    "charging_mode": "value",
    "component_id": "value",
    "create_since": "value",
    "create_until": "value",
    "direction": "value",
    "enterprise_project_id": "value",
    "ep_id": "value",
    "flavor_name": "value",
    "group_id": "value",
    "image_name": "value",
    "ip": "value",
    "ip_list": [
      "value1"
    ],
    "ip_type": "value",
    "is_collected": true,
    "is_delegated": true,
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": "value",
    "operable": "value",
    "order_field": "value",
    "os_type": "value",
    "project_id": "value",
    "provider": "value",
    "region_id": "value",
    "resource_id_list": [
      "value1"
    ],
    "show_associated_groups": "value",
    "status": "value",
    "tag": "value",
    "tag_key": "value",
    "type": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].id
    string    resource id assigned by CMDB
  data.[N].resource_id
    string    Resource ID allocated by cloud service
  data.[N].domain_id
    string    domain id
  data.[N].name
    string    resource name
  data.[N].provider
    string    cloud service name
  data.[N].type
    string    resource type
  data.[N].project_id
    string    project id in OpenStack
  data.[N].project_name
    string    Sub-project name of the region
  data.[N].region_id
    string    region id
  data.[N].ep_id
    string    enterprise project id
  data.[N].ep_name
    string    Enterprise Project Name
  data.[N].tags.[N].key
    string    label key.
  data.[N].tags.[N].value
    string    label value.
  data.[N].agent_id
    string    uniagent id
  data.[N].agent_state
    string    UniAgent status
  data.[N].properties
    object    Detailed Resource Attributes
  data.[N].ingest_properties.{*}
    string    Attribute Collection
  data.[N].is_delegated
    boolean    delegated
  data.[N].inner_ip
    string    Internal IP address of the resource
  data.[N].operable
    string    Whether user-defined resources can be operational instances
  data.[N].is_associate_group
    boolean    designated group association has been established
  data.[N].associated_group_list.[N]
    array<string>    list composed of group information associated with resources
  data.[N].create_time
    string    Creation time, referenced to the ISO8601 standard format
  data.[N].update_time
    string    Modify the time according to the ISO8601 standard format
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "agent_id": "9cf256e04bbe49f89593cfb66a3b5956",
      "agent_state": "ONLINE",
      "associated_group_list": null,
      "create_time": "2025-08-05T07:13:55.000+00:00",
      "domain_id": "dc2d76541f754d68a4c8d150262d92c2",
      "ep_id": "0",
      "ep_name": "default",
      "id": "6891f55f1c083f512c6b222c",
      "ingest_properties": null,
      "inner_ip": "192.168.3.104",
      "is_associate_group": null,
      "is_delegated": null,
      "name": "auto-script-runbook-0005-0003",
      "operable": null,
      "project_id": "10a6c23c2a1044779794798beb067c94",
      "project_name": "testregion",
      "properties": {
        "ExtVolumesAttached": [
          {
            "bootIndex": "0",
            "device": "/dev/vda",
            "id": "3bd6d353-979e-43d8-8936-ce2e246d79fd"
          }
        ],
        "OsDcfDiskConfig": "MANUAL",
        "OsExtAz": "test11",
        "OsExtStsPowerState": 1,
        "OsExtStsVmState": "active",
        "OsSrvUsgLaunchedAt": "2025-08-05T07:14:07.000000",
        "accessIpv4": "",
        "accessIpv6": "",
        "addresses": [
          {
            "OsExtIpsMacAddr": "fa:16:3e:a3:fe:63",
            "OsExtIpsPortId": "05f5d9db-bb16-404a-a2a5-a5969942f330",
            "OsExtIpsType": "fixed",
            "addr": "192.168.3.104",
            "primary": true,
            "version": 4
          }
        ],
        "configDrive": "",
        "flavor": {
          "disk": "0",
          "id": "x1.1u.1g",
          "name": "x1.1u.1g",
          "ram": "1024",
          "vcpus": "1"
        },
        "hostId": "52db359758486a662c841d888b49d0d0a184208e497e2a0eb0f065f7",
        "hostName": "auto-script-runbook-0005-0003",
        "hostStatus": "UP",
        "locked": false,
        "metadata": {
          "chargingMode": "0",
          "imageName": "CentOS 7.5 64bit",
          "meteringImageId": "e0adce3a-a4d2-4207-9018-69ce64b4426a",
          "meteringImageType": "gold",
          "meteringResourcesPerCode": "x1.1u.1g.linux",
          "osBit": "64",
          "osType": "Linux",
          "vpcId": "7a7087df-cca1-4fab-9aae-c2105a1a49fb"
        },
        "osextsrvattr": {
          "host": "52db359758486a662c841d888b49d0d0a184208e497e2a0eb0f065f7",
          "hostName": "auto-script-runbook-0005-0003",
          "hypervisorHostName": "52db359758486a662c841d888b49d0d0a184208e497e2a0eb0f065f7",
          "instanceName": "instance-013ea14f",
          "kernelId": "",
          "launchIndex": 0,
          "ramdiskId": "",
          "reservationId": "r-hnvhg2wd",
          "rootDeviceName": "/dev/vda"
        },
        "progress": 0,
        "schedulerHints": {},
        "securityGroup": [
          {
            "id": "9e262f72-2f9a-4534-8a56-412710913895",
            "name": "default"
          }
        ],
        "status": "ACTIVE",
        "userId": "a0ea25cd3a7549208e93971d80424481"
      },
      "provider": "ecs",
      "region_id": "testregion",
      "resource_id": "37b64b7c-cdc9-4c2b-8f34-b8fa450bfbd2",
      "tags": [
        {
          "key": "_sys_type_hcss_x",
          "value": ""
        }
      ],
      "type": "cloudservers",
      "update_time": "2025-08-05T08:04:05.000+00:00"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
