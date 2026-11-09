# ListAuthorizedResources

This API is used to return a list of resources that you can read. The resources can be filtered by multiple dimensions. If you do not have the permissions to read any resource, this API returns an empty list.

- Service: RMS (RMS)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/resources`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --ep_id
    optional    array    query    Specifies the list of enterprise project IDs.
  --id
    optional    string    query    Specifies the resource ID.
  --limit
    optional    integer    query    Specifies the maximum number of resources to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --name
    optional    string    query    Specifies the resource name.
  --project_id
    optional    array    query    Specifies the project ID.
  --region_id
    optional    array    query    Specifies the region ID list.
  --tag
    optional    object    query    Specifies the tag.
  --type
    optional    array    query    Specifies the resource type (provider.type).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RMS ListAuthorizedResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RMS ListAuthorizedResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "ep_id": [
      "value1"
    ],
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "project_id": [
      "value1"
    ],
    "region_id": [
      "value1"
    ],
    "tag": "value",
    "type": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RMS ListAuthorizedResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].id
    string    Specifies the resource ID.
  resources.[N].name
    string    Specifies the resource name.
  resources.[N].provider
    string    Specifies the provider name.
  resources.[N].type
    string    Specifies the resource type.
  resources.[N].region_id
    string    Specifies the region ID.
  resources.[N].project_id
    string    Specifies the project ID in OpenStack.
  resources.[N].project_name
    string    Specifies the project name in OpenStack.
  resources.[N].ep_id
    string    Specifies the enterprise project ID.
  resources.[N].ep_name
    string    Specifies the enterprise project name.
  resources.[N].checksum
    string    Specifies the resource checksum.
  resources.[N].created
    string    Specifies the time when the resource is created.
  resources.[N].updated
    string    Specifies the time when the resource is updated.
  resources.[N].provisioning_state
    string    Specifies the status of the operation that causes the resource change.
  resources.[N].tags.{*}
    string    Specifies the resource tag.
  resources.[N].properties.{*}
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
  "page_info": {
    "current_count": 2,
    "next_marker": "CAESJhIkNGEzNWYxMmYtZjM0NC00YTNkLWE1NDEtZWFjMDBiNDIzMjg1GgTGWJss"
  },
  "resources": [
    {
      "checksum": "3a0075409edb156a74e041b7479f0d5993be1d62b4ccd2af3a1dd01ec80c8b39",
      "created": "2019-11-20T06:24:43Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "00337e93-82d1-40ca-911f-07cff94587cc",
      "name": "dev_machine",
      "project_id": "39c2af998c334ed6bcbb75b27318f7cc",
      "project_name": "cn-north-1",
      "properties": {
        "ExtVolumesAttached": [
          {
            "bootIndex": "0",
            "device": "/dev/vda",
            "id": "010d940e-a73e-417b-85ae-51b76c0d2ba0"
          }
        ],
        "OS-EXT-SRV-ATTR": {
          "host": "cn-north-1a-pod01.cn-north-1",
          "hostName": "dev-machine",
          "hypervisorHostName": "nova001@2",
          "instanceName": "instance-0009cb50",
          "kernelId": "",
          "launchIndex": 0,
          "ramdiskId": "",
          "reservationId": "r-hhux9o7m",
          "rootDeviceName": "/dev/vda"
        },
        "OsDcfDiskConfig": "MANUAL",
        "OsExtAz": "cn-north-1a",
        "OsExtStsPowerState": 1,
        "OsExtStsVmState": "active",
        "OsSrvUsgLaunchedAt": "2019-11-20T06:24:56.000000",
        "accessIpv4": "",
        "accessIpv6": "",
        "addresses": [
          {
            "OsExtIpsMacAddr": "fa:16:3e:6e:cf:33",
            "OsExtIpsPortId": "f2fa750a-e2ab-434f-b14a-bfe7c8cea0cc",
            "OsExtIpsType": "fixed",
            "addr": "192.168.1.212",
            "version": 4
          },
          {
            "OsExtIpsMacAddr": "fa:16:3e:6e:cf:33",
            "OsExtIpsPortId": "f2fa750a-e2ab-434f-b14a-bfe7c8cea0cc",
            "OsExtIpsType": "floating",
            "addr": "100.85.225.33",
            "version": 4
          }
        ],
        "configDrive": "",
        "flavor": {
          "disk": "0",
          "id": "Si2.large.2",
          "name": "Si2.large.2",
          "ram": "4096",
          "vcpus": "2"
        },
        "hostId": "3c381dcfc3e628c1a504ad94ba8c4e89081306455273701333f32921",
        "hostName": "dev-machine",
        "hostStatus": "UP",
        "locked": false,
        "metadata": {
          "chargingMode": "0",
          "imageName": "resource-manager-devmachine-template",
          "meteringImageId": "9bcaace4-b8da-4008-a352-3f72e1f25333",
          "meteringImageType": "private",
          "meteringResourcesPerCode": "si2.large.2.linux",
          "osBit": "64",
          "vpcId": "cf403ef5-90df-4e7e-829d-5d21b1cb7d1e"
        },
        "progress": 0,
        "securityGroup": [
          {
            "id": "5d55b397-ad9c-462d-af72-6599cb941c49",
            "name": "default"
          }
        ],
        "status": "ACTIVE",
        "userId": "e311190745e94cc09d62d5779e55912d"
      },
      "provider": "ecs",
      "provisioning_state": "Succeeded",
      "region_id": "cn-north-1",
      "tags": {
        "usage": "Display"
      },
      "type": "cloudservers",
      "updated": "2020-07-17T08:30:52Z"
    },
    {
      "checksum": "1e842c35b38c7e3fb2bf5f42c4b80d4499fd17b6a48f431ae70c088ee6b94e02",
      "created": "2020-04-02T09:43:42.419Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "1b3d6316-1324-4c81-a573-0498fb5cf3dd",
      "name": "union-sdk-0008-volume-0000",
      "project_id": "15caceb7599f4ee3a770dbb70ad69bdd",
      "project_name": "cn-north-1",
      "properties": {
        "attachments": [
          {
            "attachedAt": "2020-04-02T09:44:19.690741",
            "attachmentId": "5381ca24-22a1-4033-8429-0edc273aabdd",
            "device": "/dev/vda",
            "id": "1b3d6316-1324-4c81-a573-0498fb5cf3dd",
            "serverId": "f040e414-7bec-40ea-a781-94f6140a79dd",
            "volumeId": "1b3d6316-1324-4c81-a573-0498fb5cf3dd"
          }
        ],
        "availabilityZone": "cn-north-6b",
        "bootable": "true",
        "encrypted": false,
        "metadata": {
          "attachedMode": "rw",
          "readonly": "False"
        },
        "multiattach": false,
        "replicationStatus": "disabled",
        "shareable": false,
        "size": "50",
        "status": "in-use",
        "userId": "fe26004739884f2ba33d493ecce920a6",
        "volHostAttrHost": "cn-north-1b-pod02.cn-north-1#SATA",
        "volTenantAttrTenantId": "15caceb7599f4ee3a770dbb70ad69b2b",
        "volumeImageMetadata": {
          "checksum": "99914b932bd37a50b983c5e7c90ae93b",
          "containerFormat": "bare",
          "diskFormat": "zvhd2",
          "id": "a3b91e21-b180-491c-b3e2-73d87e416635",
          "imageDisplayName": {
            "en-US": "Public-Pod-EulerOS-BaseTemplate-2.2.13-x86_64-Standard for Resource",
            "zh-CN": "Public-Pod-EulerOS-BaseTemplate-2.2.13-x86_64-Standard for Resource"
          },
          "imageSize": "457113600",
          "imageSourceType": "uds",
          "imageType": "gold",
          "isregistered": "true",
          "minDisk": "50",
          "minRam": "0",
          "name": "Public-Pod-EulerOS-BaseTemplate-2.2.13-x86_64-Standard",
          "osBit": "64",
          "osType": "Linux",
          "osVersion": "EulerOS 2.2 64bit",
          "platform": "EulerOS",
          "size": 2,
          "supportKvm": "true",
          "virtualEnvType": "FusionCompute"
        },
        "volumeType": "SATA"
      },
      "provider": "evs",
      "provisioning_state": "Succeeded",
      "region_id": "cn-north-1",
      "tags": {
        "usage": "Display"
      },
      "type": "volumes",
      "updated": "2020-04-02T09:44:26.666Z"
    }
  ]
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
