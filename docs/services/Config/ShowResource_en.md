# ShowResource

This API is used to query details about a specific resource based on its ID.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/resources/{{resource_id}}`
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
```

## Examples

```bash
hcloud Config ShowResource --cli-profile=profileName --domain_id=value --resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Specifies the resource ID.
  name
    string    Specifies the resource name.
  provider
    string    Specifies the provider name.
  type
    string    Specifies the resource type.
  region_id
    string    Specifies the region ID.
  project_id
    string    Specifies the project ID in OpenStack.
  project_name
    string    Specifies the project name in OpenStack.
  ep_id
    string    Specifies the enterprise project ID.
  ep_name
    string    Specifies the enterprise project name.
  checksum
    string    Specifies the resource checksum.
  created
    string    Specifies the time when the resource is created.
  updated
    string    Specifies the time when the resource is updated.
  provisioning_state
    string    Specifies the status of the operation that causes the resource change.
  tags.{*}
    string    Specifies the resource tag.
  properties.{*}
    object    Specifies the resource properties.
  state
    string    Resource state. The value can be normal or deleted.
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
    "usage": "Display"
  },
  "type": "cloudservers",
  "updated": "2020-07-17T08:30:52Z"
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
### Error response example (HTTP 404)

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
