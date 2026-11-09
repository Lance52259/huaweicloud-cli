# ShowResourceById

Specify a resource ID to return the detailed information of the resource. The current user must have the resourcecenter::getResourceByType permission. For example, to query an ECS cloud server, the corresponding RC resource type is ecs.cloudservers, where provider is ecs and type is cloudservers.

- Service: RC (RC)
- API Version: v1
- Request: `GET /v1/resource-center/provider/{{provider}}/type/{{type}}/resources/{{resource_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --provider
    required    string    path    Cloud service name
  --resource_id
    required    string    path    Resource ID
  --type
    required    string    path    Resource type name
```

## Examples

```bash
hcloud RC ShowResourceById --cli-profile=profileName --provider=value --resource_id=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Resource ID
  name
    string    Resource name
  provider
    string    Cloud service name
  type
    string    Resource type
  region_id
    string    Region ID
  project_id
    string    Project ID in OpenStack
  project_name
    string    Project name in OpenStack
  ep_id
    string    Enterprise project ID
  ep_name
    string    Enterprise project name
  checksum
    string    Resource detail checksum
  created
    string    Resource creation time
  updated
    string    Resource update time
  provisioning_state
    string    Resource provisioning state
  tags.{*}
    string    Resource tags
  properties.{*}
    object    Resource detail properties
  state
    string    Resource state, Normal (retained) / Deleted
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
    "usage": "display"
  },
  "type": "cloudservers",
  "updated": "2020-07-17T08:30:52Z"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
