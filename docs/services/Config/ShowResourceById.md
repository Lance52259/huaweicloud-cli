# ShowResourceById

指定资源ID，返回该资源的详细信息，需要当前用户有rms:resources:get权限。比如查询云服务器，对应的Config资源类型是ecs.cloudservers，其中provider为ecs，type为cloudservers。Config支持的服务和资源类型参见[支持的服务和区域](https://console.huaweicloud.com/eps/#/resources/supported)。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/provider/{{provider}}/type/{{type}}/resources/{{resource_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --provider
    required    string    path    云服务名称
  --resource_id
    required    string    path    资源ID
  --type
    required    string    path    资源类型名称
```

## 请求示例

1. 执行 `hcloud Config ShowResourceById --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowResourceById --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value",
    "provider": "value",
    "resource_id": "value",
    "type": "value"
  }
}
```

```bash
hcloud Config ShowResourceById --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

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
    "usage": "展示"
  },
  "type": "cloudservers",
  "updated": "2020-07-17T08:30:52Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
