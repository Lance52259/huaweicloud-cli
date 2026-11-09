# CreateOrder

创建订单。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/bundles/subscribe/order`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resources.[N].create_services.product_id
    required    string    body    产品ID。
    > - 获取方式详见产品套餐管理ListProduct："GET  /v1/{project_id}/product"。
  --resources.[N].create_services.root_volume.size
    required    integer    body    磁盘容量，单位GB，数值约束为10的倍数。
    * `系统盘` minLength: 10，maxLength: 1024
    * `数据盘` minLength: 10，maxLength: 32768
  --resources.[N].create_services.root_volume.type
    required    string    body    磁盘类型，获取可用磁盘类型详见接口磁盘管理ListVolumeType。
    * `ESSD` - 极速型SSD
    * `SSD` - 超高IO
    * `GPSSD` - 通用型SSD
    * `SAS` - 高IO
    * `SATA` - 普通IO
  --resources.[N].create_services.server_group_id
    required    string    body    服务器组ID, 云应用创建服务组时生成。
  --resources.[N].create_services.subnet_id
    required    string    body    子网ID。
  --resources.[N].create_services.vpc_id
    required    string    body    自动开户的时候,用于LiteAs第一次开户传进来。
  --resources.[N].subscription_num
    required    integer    body    订购数量。
  --type
    required    string    body    createApps【添加云应用】。
  --resources.[N].add_volumes.service_id
    optional    string    body    服务ID。
  --resources.[N].add_volumes.volumes.[N].cluster_id
    optional    string    body    云服务器系统盘对应的存储池的ID。
  --resources.[N].add_volumes.volumes.[N].size
    optional    integer    body    磁盘容量，单位GB，数值约束为10的倍数。
    * `系统盘` minLength: 10，maxLength: 1024
    * `数据盘` minLength: 10，maxLength: 32768
  --resources.[N].add_volumes.volumes.[N].type
    optional    string    body    磁盘类型，获取可用磁盘类型详见接口磁盘管理ListVolumeType。
    * `ESSD` - 极速型SSD
    * `SSD` - 超高IO
    * `GPSSD` - 通用型SSD
    * `SAS` - 高IO
    * `SATA` - 普通IO
  --resources.[N].cloud_service_console_url
    optional    string    body    支付后跳转的地址。
  --resources.[N].create_services.availability_zone
    optional    string    body    可用分区。
    > - 将服务创建到指定的可用分区，如果不指定则使用系统随机的可用分区。
    > - 获取方式详见可用区管理ListAvailabilityZone："GET  /v1/{project_id}/availability-zone"。
  --resources.[N].create_services.data_volumes.[N].cluster_id
    optional    string    body    云服务器系统盘对应的存储池的ID。
  --resources.[N].create_services.data_volumes.[N].size
    optional    integer    body    磁盘容量，单位GB，数值约束为10的倍数。
    * `系统盘` minLength: 10，maxLength: 1024
    * `数据盘` minLength: 10，maxLength: 32768
  --resources.[N].create_services.data_volumes.[N].type
    optional    string    body    磁盘类型，获取可用磁盘类型详见接口磁盘管理ListVolumeType。
    * `ESSD` - 极速型SSD
    * `SSD` - 超高IO
    * `GPSSD` - 通用型SSD
    * `SAS` - 高IO
    * `SATA` - 普通IO
  --resources.[N].create_services.flavor_id
    optional    string    body    规格ID。
  --resources.[N].create_services.nics.[N].ip_address
    optional    string    body    IP地址。
  --resources.[N].create_services.nics.[N].subnet_id
    optional    string    body    网卡对应的子网ID。
  --resources.[N].create_services.os_type
    optional    string    body    操作系统类型，当前仅支持Windows
    - Linux
    - Windows
  --resources.[N].create_services.ou_name
    optional    string    body    OU名称，在对接AD时使用，需提前在AD中创建OU。
  --resources.[N].create_services.root_volume.cluster_id
    optional    string    body    云服务器系统盘对应的存储池的ID。
  --resources.[N].create_services.security_groups.[N].id
    optional    string    body    安全组ID。
  --resources.[N].create_services.security_groups.[N].name
    optional    string    body    安全组名称。
  --resources.[N].create_services.service_type
    optional    string    body    云服务类型，云桌面固定为DEDICATED。
  --resources.[N].create_services.update_access_agent
    optional    boolean    body    是否自动升级hda版本。
  --resources.[N].is_auto_renew
    optional    integer    body    订购关系当前是否是自动续费：0 否 1 是。
  --resources.[N].period_num
    optional    integer    body    订购周期数取值大于0。
  --resources.[N].period_type
    optional    integer    body    包周期订单订购周期类型：2：月；3：年；4：包小时（仅限带宽加油包购买场景使用）5：绝对时间；（追加附属资源场景使用，比如主机上追加云硬盘）6：一次性（chargingMode=1 一次性计费场景使用），必填。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp CreateOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp CreateOrder --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "resources": [
      {
        "add_volumes": {
          "service_id": "string",
          "volumes": [
            {
              "cluster_id": "c950ee97-587c-4f24-8a74-3367e3da570f",
              "size": 10,
              "type": "SSD"
            }
          ]
        },
        "cloud_service_console_url": "http://10.*.*.0:8003/v1/{project_id}/bundles/services/create",
        "create_services": {
          "availability_zone": "cn-north-5a",
          "data_volumes": [
            {
              "cluster_id": "c950ee97-587c-4f24-8a74-3367e3da570f",
              "size": 10,
              "type": "SSD"
            }
          ],
          "flavor_id": "c3.large.4",
          "nics": [
            {
              "ip_address": "string",
              "subnet_id": "197c1aa4-2611-48bd-a3af-ac4ce2c17c4c"
            }
          ],
          "os_type": "Windows",
          "ou_name": "string",
          "product_id": "workspacehost.s.large2.p01",
          "root_volume": {
            "cluster_id": "c950ee97-587c-4f24-8a74-3367e3da570f",
            "size": 10,
            "type": "SSD"
          },
          "security_groups": [
            {
              "id": "string",
              "name": "string"
            }
          ],
          "server_group_id": "1",
          "service_type": "string",
          "subnet_id": "197c1aa4-2611-48bd-a3af-ac4ce2c17c4c",
          "update_access_agent": true,
          "vpc_id": "string"
        },
        "is_auto_renew": 1,
        "period_num": 3,
        "period_type": 3,
        "subscription_num": 3
      }
    ],
    "type": "createApps"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp CreateOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS23060117315YQ6Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
