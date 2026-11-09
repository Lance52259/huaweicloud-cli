# ShowResourceHistory

查询资源与资源关系的变更历史

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/resources/{{resource_id}}/history`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --resource_id
    required    string    path    资源ID
  --chronological_order
    optional    string    query    指定返回数据的时间顺序，默认为倒序
  --earlier_time
    optional    integer    query    指定查询范围的起始时间点，如果不设置此参数，默认为最早的时间
  --later_time
    optional    integer    query    指定查询范围的结束时间点，如果不设置此参数，默认为当前时间
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Config ShowResourceHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowResourceHistory --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config ShowResourceHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].domain_id
    string    用户id
  items.[N].resource_id
    string    资源id
  items.[N].resource_type
    string    资源类型
  items.[N].capture_time
    string    该资源在Config系统捕获时间
  items.[N].status
    string    资源状态
  items.[N].relations.[N].relation_type
    string    关系类型
  items.[N].relations.[N].from_resource_type
    string    源资源类型
  items.[N].relations.[N].to_resource_type
    string    目的资源类型
  items.[N].relations.[N].from_resource_id
    string    源资源ID
  items.[N].relations.[N].to_resource_id
    string    目的资源ID
  items.[N].resource.id
    string    资源id
  items.[N].resource.name
    string    资源名称
  items.[N].resource.provider
    string    云服务名称
  items.[N].resource.type
    string    资源类型
  items.[N].resource.region_id
    string    区域id
  items.[N].resource.project_id
    string    Openstack中的项目id
  items.[N].resource.project_name
    string    Openstack中的项目名称
  items.[N].resource.ep_id
    string    企业项目id
  items.[N].resource.ep_name
    string    企业项目名称
  items.[N].resource.checksum
    string    资源详情校验码
  items.[N].resource.created
    string    资源创建时间
  items.[N].resource.updated
    string    资源更新时间
  items.[N].resource.provisioning_state
    string    资源操作状态
  items.[N].resource.tags.{*}
    string    资源Tag
  items.[N].resource.properties.{*}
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
