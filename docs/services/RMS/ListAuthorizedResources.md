# ListAuthorizedResources

返回当前用户有权限读取的资源列表，可以通过多种维度进行过滤。当用户没有查询任何资源的权限时，此接口会返回空列表。

- 云服务：RMS（RMS）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/resources`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --ep_id
    optional    array    query    企业项目ID列表
  --id
    optional    string    query    资源ID
  --limit
    optional    integer    query    最大的返回数量。
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --name
    optional    string    query    资源名称
  --project_id
    optional    array    query    项目ID
  --region_id
    optional    array    query    区域ID列表
  --tag
    optional    object    query    标签
  --type
    optional    array    query    资源类型（provider.type）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RMS ListAuthorizedResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RMS ListAuthorizedResources --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RMS ListAuthorizedResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].id
    string    资源id
  resources.[N].name
    string    资源名称
  resources.[N].provider
    string    云服务名称
  resources.[N].type
    string    资源类型
  resources.[N].region_id
    string    区域id
  resources.[N].project_id
    string    Openstack中的项目id
  resources.[N].project_name
    string    Openstack中的项目名称
  resources.[N].ep_id
    string    企业项目id
  resources.[N].ep_name
    string    企业项目名称
  resources.[N].checksum
    string    资源详情校验码
  resources.[N].created
    string    资源创建时间
  resources.[N].updated
    string    资源更新时间
  resources.[N].provisioning_state
    string    资源操作状态
  resources.[N].tags.{*}
    string    资源Tag
  resources.[N].properties.{*}
    object    资源详细属性
  page_info.current_count
    integer    当前页的资源数量
  page_info.next_marker
    string    下一页的marker
```

## 输出示例

### 成功响应示例（HTTP 200）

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
        "usage": "展示"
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
            "zh-CN": "Public-Pod-EulerOS-BaseTemplate-2.2.13-x86_64-Standard（制作资源镜像专用）"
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
        "usage": "展示"
      },
      "type": "volumes",
      "updated": "2020-04-02T09:44:26.666Z"
    }
  ]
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
