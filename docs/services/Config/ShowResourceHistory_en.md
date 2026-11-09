# ShowResourceHistory

This API is used to query change records of a resource and its relationships with other resources.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/resources/{{resource_id}}/history`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --resource_id
    required    string    path    Specifies the resource ID.
  --chronological_order
    optional    string    query    Specifies the time sequence of the data to return. The default value is Reverse.
  --earlier_time
    optional    integer    query    Specifies the start time of the query. If you do not set this parameter, the action returns paginated results starting from the earliest history item.
  --later_time
    optional    integer    query    Specifies the end time of the query. If you do not set this parameter, the current time is used by default.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ShowResourceHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ShowResourceHistory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value",
    "resource_id": "value"
  },
  "query": {
    "chronological_order": "value",
    "earlier_time": 1,
    "later_time": 1,
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ShowResourceHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].domain_id
    string    Specifies the user ID.
  items.[N].resource_id
    string    Specifies the resource ID.
  items.[N].resource_type
    string    Specifies the resource type.
  items.[N].capture_time
    string    Specifies the time when the resource is captured by Config.
  items.[N].status
    string    Specifies the resource status.
  items.[N].relations.[N].relation_type
    string    Specifies the relationship type.
  items.[N].relations.[N].from_resource_type
    string    Specifies the type of the source resource.
  items.[N].relations.[N].to_resource_type
    string    Specifies the type of the destination resource.
  items.[N].relations.[N].from_resource_id
    string    Specifies the source resource ID.
  items.[N].relations.[N].to_resource_id
    string    Specifies the destination resource ID.
  items.[N].resource.id
    string    Specifies the resource ID.
  items.[N].resource.name
    string    Specifies the resource name.
  items.[N].resource.provider
    string    Specifies the provider name.
  items.[N].resource.type
    string    Specifies the resource type.
  items.[N].resource.region_id
    string    Specifies the region ID.
  items.[N].resource.project_id
    string    Specifies the project ID in OpenStack.
  items.[N].resource.project_name
    string    Specifies the project name in OpenStack.
  items.[N].resource.ep_id
    string    Specifies the enterprise project ID.
  items.[N].resource.ep_name
    string    Specifies the enterprise project name.
  items.[N].resource.checksum
    string    Specifies the resource checksum.
  items.[N].resource.created
    string    Specifies the time when the resource is created.
  items.[N].resource.updated
    string    Specifies the time when the resource is updated.
  items.[N].resource.provisioning_state
    string    Specifies the status of the operation that causes the resource change.
  items.[N].resource.tags.{*}
    string    Specifies the resource tag.
  items.[N].resource.properties.{*}
    object    Specifies the resource properties.
  page_info.current_count
    integer    Specifies the resource quantity on the current page.
  page_info.next_marker
    string    Specifies the marker value of the next page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "capture_time": "2020-10-12T07:44:40.167Z",
      "domain_id": "9548dff51b6849fab3d7353d631158ee",
      "relations": [
        {
          "from_resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
          "from_resource_type": "ecs.cloudservers",
          "relation_type": "contains",
          "to_resource_id": "3813d6d3-ef88-47b1-b343-cdf6390c6dcb",
          "to_resource_type": "vpc.publicips"
        },
        {
          "from_resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
          "from_resource_type": "ecs.cloudservers",
          "relation_type": "isAttachedTo",
          "to_resource_id": "0075ed19-59dd-49be-961d-117bb6fbfd3e",
          "to_resource_type": "evs.volumes"
        },
        {
          "from_resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
          "from_resource_type": "ecs.cloudservers",
          "relation_type": "isAssociatedWith",
          "to_resource_id": "8cca3002-00af-4812-a853-b7a6fbee06a4",
          "to_resource_type": "vpc.securityGroups"
        },
        {
          "from_resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
          "from_resource_type": "ecs.cloudservers",
          "relation_type": "isAttachedTo",
          "to_resource_id": "f4a107eb-4c6d-4dc8-88d8-de337923956f",
          "to_resource_type": "evs.volumes"
        },
        {
          "from_resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
          "from_resource_type": "ecs.cloudservers",
          "relation_type": "isContainedIn",
          "to_resource_id": "ff13d70d-17e5-4ec8-945a-c874e0db99d3",
          "to_resource_type": "vpc.vpcs"
        }
      ],
      "resource": {
        "checksum": "30482e7e4f2fc6e9842689c5d498cd13862def3c7369e9216af87c2198557b28",
        "created": "2020-10-12T07:44:10Z",
        "ep_id": "0",
        "ep_name": "default",
        "id": "6af96128-d58d-426c-91e0-b38144c0f112",
        "name": "david-test-cce-49831-bh9ax",
        "project_id": "15caceb7599f4ee3a770dbb70ad69b2b",
        "project_name": "cn-north-6",
        "properties": {
          "ExtVolumesAttached": [
            {
              "bootIndex": "0",
              "device": "/dev/vda",
              "id": "f4a107eb-4c6d-4dc8-88d8-de337923956f"
            },
            {
              "bootIndex": "-1",
              "device": "/dev/vdb",
              "id": "0075ed19-59dd-49be-961d-117bb6fbfd3e"
            }
          ],
          "OS-EXT-SRV-ATTR": {
            "host": "cn-north-6a-pod01.cn-north-6",
            "hostName": "david-test-cce-49831-bh9ax",
            "hypervisorHostName": "nova001@83",
            "instanceName": "instance-000b2c2d",
            "kernelId": "",
            "launchIndex": 0,
            "ramdiskId": "",
            "reservationId": "r-l8y8evjo",
            "rootDeviceName": "/dev/vda"
          },
          "OsDcfDiskConfig": "MANUAL",
          "OsExtAz": "cn-north-6a",
          "OsExtStsPowerState": 1,
          "OsExtStsVmState": "active",
          "OsSrvUsgLaunchedAt": "2020-10-12T07:44:23.000000",
          "accessIpv4": "",
          "accessIpv6": "",
          "addresses": [
            {
              "OsExtIpsMacAddr": "fa:16:3e:99:ec:b1",
              "OsExtIpsPortId": "a7bfdd6f-3a56-4bbb-b37e-1b9ccac1ac96",
              "OsExtIpsType": "fixed",
              "addr": "192.168.238.230",
              "version": 4
            }
          ],
          "configDrive": "",
          "flavor": {
            "disk": "0",
            "id": "Si3.large.2",
            "name": "Si3.large.2",
            "ram": "4096",
            "vcpus": "2"
          },
          "hostId": "7f007da24f79bc37782d3440e3d4faa374c0eb555c1dfc98b687c996",
          "hostName": "david-test-cce-49831-bh9ax",
          "hostStatus": "UP",
          "locked": false,
          "metadata": {
            "chargingMode": "0",
            "imageName": "CCE_images_EulerOS-Node-CCE20.7.1.B003-v1.17.9-r0-amd64-f8389e5c3d65dc7b5bf8f10924d2fc16e35588fc-20200808144721",
            "meteringImageId": "e8b32b27-a103-4a1f-b955-5d6be46ae9da",
            "meteringImageType": "gold",
            "meteringResourcesPerCode": "si3.large.2.linux",
            "osBit": "64",
            "vpcId": "ff13d70d-17e5-4ec8-945a-c874e0db99d3"
          },
          "progress": 0,
          "securityGroup": [
            {
              "id": "8cca3002-00af-4812-a853-b7a6fbee06a4",
              "name": "david-test-cce-cce-node-8x31o"
            }
          ],
          "status": "ACTIVE",
          "userId": "07729a673f8026624f3ec006f3b3cda9"
        },
        "provider": "ecs",
        "provisioning_state": "Succeeded",
        "region_id": "cn-north-6",
        "tags": {
          "CCE-Dynamic-Provisioning-Node": "80fbd7d5-0c5e-11eb-bc0e-0255ac101e85"
        },
        "type": "cloudservers",
        "updated": "2020-10-12T07:44:38Z"
      },
      "resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "resource_type": "ecs.cloudservers",
      "status": "ResourceChanged.UPDATE"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "CAESJjE2MDI0ODg2Nzc1NDYtNWY4NDA5NjU4YmI5MDUxZDBhMWEzMmJjGgQCXWaw"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
