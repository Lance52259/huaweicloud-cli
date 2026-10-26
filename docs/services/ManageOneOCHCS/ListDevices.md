# ListDevices

查询资源设备列表。
|SLA项|定义|
|-----|-----|
|请求成功率| ≥99.9%|
|可用性|Tier 1|
|数据一致性|最终一致，不一致时长<1min|
|吞吐量|60次/分钟|
|TP50请求时延|500 ms|
|TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/moautoops/v1/resource-types/{{resourceType}}/devices`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resourceType
    required    string    path    资源类型。可取值为：
    * cloud_vm  （弹性云服务器）
    * cloud_bms（裸金属服务器）
    * SYS_X86Server（服务器）
    * sys_vm（管理虚拟机）
    * all（所有资源设备）
  --DeviceListRequest
    required    object    body    -
  --agentId
    optional    string    body    agent id，最大长度128。
  --agentStatus
    optional    string    body    agent状态。可取值为：
    * install  （已安装）
    * uninstall（未安装）
    * installing（安装中）
    * install_fail（安装失败）
    * uninstalling （卸载中）
    * all（所有）
  --azoneName
    optional    string    body    可用分区名称，最大长度256。
  --bizRegionId
    optional    string    body    区域id，最大长度64。
  --bizRegionName
    optional    string    body    区域名称，最大长度64。
  --clusterName
    optional    string    body    集群名称，最大长度64。
  --createTime
    optional    integer    body    创建时间戳，最大长度14。
  --deployable
    optional    boolean    body    是否支持卸载和安装。
  --deviceIds.[N]
    optional    array<string>    body    设备id集合，最大长度5000。
  --deviceType
    optional    string    body    设备类型。可取值为：
    * cloud_vm  （弹性云服务器）
    * cloud_bms（裸金属服务器）
    * SYS_UNITY_HOST（服务器）
    * sys_vm（管理虚拟机）
    * all（所有资源设备）
  --eip
    optional    string    body    设备弹性ip，最大长度128。
  --id
    optional    string    body    设备Id，最大长度128。
  --ip
    optional    string    body    IP，最大长度128。
  --limit
    optional    integer    body    数量，最大值为1000。
  --mgmtIp
    optional    string    body    内部浮动ip，最大长度128。
  --name
    optional    string    body    资源设备名称，最大长度64。
  --offset
    optional    integer    body    偏移。
  --osType
    optional    string    body    设备操作系统类型，最大长度64。
  --osVersion
    optional    string    body    设备操作系统版本，最大长度64。
  --regionIds.[N]
    optional    array<string>    body    Region id集合，填写region在资源管理（CMDB）中的resId，最大长度5000。
  --resourcePoolName
    optional    string    body    资源池名称，最大长度64。
  --runningStatus
    optional    string    body    运行状态。可取值为：
    * online  （在线）
    * offline  （离线）
    * all  （所有）
  --sort
    optional    string    body    排序字段。可取值为：
    * name
    * ip
    * eip
    * createTime
  --updateTime
    optional    integer    body    更新时间戳，最大长度14。
  --vdcName
    optional    string    body    VDC名称，最大长度64。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ListDevices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListDevices --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "DeviceListRequest": "value",
    "agentId": "value",
    "agentStatus": "value",
    "azoneName": "value",
    "bizRegionId": "value",
    "bizRegionName": "value",
    "clusterName": "value",
    "createTime": 1,
    "deployable": true,
    "deviceIds": [
      {}
    ],
    "deviceType": "value",
    "eip": "value",
    "id": "value",
    "ip": "value",
    "limit": 1,
    "mgmtIp": "value",
    "name": "value",
    "offset": 1,
    "osType": "value",
    "osVersion": "value",
    "regionIds": [
      {}
    ],
    "resourcePoolName": "value",
    "runningStatus": "value",
    "sort": "value",
    "updateTime": 1,
    "vdcName": "value"
  },
  "path": {
    "resourceType": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ListDevices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "devices": [
    {
      "agentStatus": "install",
      "azoneName": "az1",
      "bizRegionName": "华东",
      "clusterName": "cescloud",
      "deviceType": "cloud_vm",
      "id": "ecs9",
      "ip": "192.168.0.1",
      "name": "ecs9",
      "osType": "linux",
      "resourcePoolName": "pool1",
      "runningStatus": "online",
      "updateTime": 0,
      "vdcName": "vdc1"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
