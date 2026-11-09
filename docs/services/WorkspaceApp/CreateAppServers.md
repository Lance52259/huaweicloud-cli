# CreateAppServers

创建云服务器接口。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/app-servers/actions/create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Service-Transaction-Id
    optional    string    header    CBC接口回调时，请求头里带上的业务ID 包周期场景必填 按需场景无。
  --X-Linked-Id
    optional    string    header    交易组件调用时下发的关联ID。
  --product_id
    required    string    body    产品ID。
    > - 获取方式详见产品套餐管理ListProduct："GET /v1/{project_id}/product"。
  --root_volume.size
    required    integer    body    磁盘容量，单位GB，数值约束为10的倍数。
    * `系统盘` minLength: 10，maxLength: 1024
    * `数据盘` minLength: 10，maxLength: 32768
  --root_volume.type
    required    string    body    磁盘类型，获取可用磁盘类型详见接口磁盘管理ListVolumeType。
    * `ESSD` - 极速型SSD
    * `SSD` - 超高IO
    * `GPSSD` - 通用型SSD
    * `SAS` - 高IO
    * `SATA` - 普通IO
  --server_group_id
    required    string    body    服务器组唯一标识。
  --subnet_id
    required    string    body    网卡对应的子网ID。
  --subscription_num
    required    integer    body    订购数量。
  --type
    required    string    body    创建云服务类型，当前仅支持创建云应用：createApps。
  --vpc_id
    required    string    body    虚拟私有云ID。
  --availability_zone
    optional    string    body    可用分区。
    > - [将服务创建到指定的可用分区，如果不指定则使用系统随机的可用分区，如果不存在中心站点，则必须指定availability_zone](tag:HW)[将服务创建到指定的可用分区](tag:HCS)。
    > - [获取方式详见可用区管理ListAvailabilityZone："GET  /v1/{project_id}/availability-zone"。](tag:HW)[获取方式详见可用区管理ListAvailabilityZone："GET  /v1/{project_id}/availability-zone/summary"。](tag:HCS)
  --create_server_extend_param.charging_mode
    optional    string    body    计费模式，取值范围：
    - prePaid-预付费，即包年包月；
    - postPaid-后付费，即按需付费；
  --create_server_extend_param.is_auto_pay
    optional    boolean    body    下单订购后，是否自动从客户的账户中支付，而不需要客户手动去进行支付。chargingMode为prePaid时生效，不传该字段时默认为客户手动支付。
    > - true ：是（自动支付）。
    > - false：否（需要客户手动支付）。
  --create_server_extend_param.is_auto_renew
    optional    boolean    body    是否是自动续订，默认不填为false。
    >- false 不自动续订。
    >- true 自动续订。
  --create_server_extend_param.period_num
    optional    integer    body    订购周期数，chargingMode为prePaid时生效且为必选值，periodNum为正整数，取值范围：
    > - periodType=2（周期类型为月）时，取值为[1，9]。
    > - periodType=3（周期类型为年）时，取值为[1，3]。
  --create_server_extend_param.period_type
    optional    integer    body    周期类型 2：包月；3：包年* chargingMode为prePaid时生效且为必选值。
  --flavor_id
    optional    string    body    规格ID。
  --nics.[N].ip_address
    optional    string    body    IP地址。
  --nics.[N].subnet_id
    optional    string    body    网卡对应的子网ID。
  --os_type
    optional    string    body    操作系统类型，当前仅支持Windows。
  --ou_name
    optional    string    body    OU名称，在对接AD时使用，需提前在AD中创建OU。
  --root_volume.cluster_id
    optional    string    body    云服务器系统盘对应的存储池的ID。
  --scheduler_hints.dedicated_host_id
    optional    string    body    云办公主机id。
  --scheduler_hints.tenancy
    optional    string    body    类型。
  --update_access_agent
    optional    boolean    body    是否自动升级hda版本。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp CreateAppServers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp CreateAppServers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "availability_zone": "az3.manage.x86",
    "create_server_extend_param": {
      "charging_mode": "postPaid",
      "is_auto_pay": false,
      "is_auto_renew": false,
      "period_num": 1,
      "period_type": 1
    },
    "flavor_id": "c3.large.4",
    "nics": [
      {
        "ip_address": "string",
        "subnet_id": "197c1aa4-2611-48bd-a3af-ac4ce2c17c4c"
      }
    ],
    "os_type": "Windows",
    "ou_name": "test",
    "product_id": "workspace.appstream.general.2xlarge.2",
    "root_volume": {
      "cluster_id": "c950ee97-587c-4f24-8a74-3367e3da570f",
      "size": 10,
      "type": "SSD"
    },
    "scheduler_hints": {
      "dedicated_host_id": "string",
      "tenancy": "string"
    },
    "server_group_id": "1",
    "subnet_id": "197c1aa4-2611-48bd-a3af-ac4ce2c17c4c",
    "subscription_num": 3,
    "type": "createApps",
    "update_access_agent": true,
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp CreateAppServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    [对于创建云应用服务器命令下发后会返回job_id，通过job_id可以查询任务的执行状态,按需购买返回该参数。](tag:HW)[对于创建云应用服务器命令下发后会返回job_id，通过job_id可以查询任务的执行状态。](tag:HCS)
  order_id
    string    订单号，创建包年包月的弹性云服务器时返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "575768277444198400",
  "order_id": "CS2310081912FP1MC"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
