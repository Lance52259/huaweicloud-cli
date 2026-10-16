# ShowDevicesSummaryV3

查询设备信息V3。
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
- 请求方式：`POST /rest/moautoops/v3/devices/summary`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    单页数据量，最大值1000，默认值为10。
  --offset
    optional    integer    query    分页索引。
  --sortBy
    optional    string    query    排序字段。可取值为：
    * name 
    * ip
    * eip
    * createTime
  --sortOrder
    optional    string    query    排序顺序。可取值为：
    * desc  （降序）
    * asc（升序）
  --belongTo
    required    string    body    管理侧还是租户侧设备。可取值为：
    * management（管理侧）
    * tenant（租户侧）
    * all（全部）
  --deviceType
    required    string    body    资源类型V3。可取值为：
    * vm  （弹性云服务器）
    * bms（裸金属服务器）
    * host（主机, 即管理节点、网络节点、计算节点等）
    * all（所有资源类型，默认值）
  --agentId
    optional    string    body    设备的agent id，最大长度128，不与agentIds、nativeId及nativeIds、sn及sns同时存在。
  --agentIds.[N]
    optional    array<string>    body    设备的agent id集合，最大个数1000。不与agentId、nativeId及nativeIds、sn及sns同时存在。
  --azoneName
    optional    string    body    可用分区名称，最大长度512。
  --clusterName
    optional    string    body    集群名称，最大长度64。
  --deployable
    optional    boolean    body    设备是否支持部署Agent。
  --eip
    optional    string    body    设备弹性ip，最大长度128。
  --installationStatus
    optional    string    body    agent状态。可取值为：
    * installed  （已安装）
    * notInstalled（未安装）
    * installing（安装中）
    * installFailed（安装失败）
    * uninstalling （卸载中）
    * all（所有）
  --ip
    optional    string    body    IP，最大长度128。
  --ips.[N]
    optional    array<string>    body    节点ip，最大个数100，IP间用逗号分割。
  --mgmtIp
    optional    string    body    内部浮动ip，最大长度128。
  --name
    optional    string    body    资源设备名称，最大长度64。
  --nativeId
    optional    string    body    设备的native id，最大长度128，不与agentId及agentIds、nativeIds、sn及sns同时存在。
  --nativeIds.[N]
    optional    array<string>    body    设备的native id集合，最大个数1000。不与agentId及agentIds、nativeId、sn及sns同时存在。
  --osType
    optional    string    body    设备操作系统类型，最大长度64。
  --osVersion
    optional    string    body    设备操作系统版本，最大长度64。
  --regionId
    optional    string    body    区域id，最大长度64。
  --regionIds.[N]
    optional    array<string>    body    设备的区域id集合，最大个数20。
  --regionName
    optional    string    body    区域名称，最大长度64。
  --resourcePoolName
    optional    string    body    资源池名称，最大长度64。
  --runningStatus
    optional    string    body    运行状态。可取值为：
    * online  （在线）
    * offline  （离线）
    * all  （所有）
  --sn
    optional    string    body    设备的sn号，最大长度128，不与agentId及agentIds、nativeId及nativeIds、sns同时存在。
  --sns.[N]
    optional    array<string>    body    设备的sn号集合，最大个数1000。不与agentId及agentIds、nativeId及nativeIds、sn同时存在。
  --vdcName
    optional    string    body    VDC名称，最大长度64。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ShowDevicesSummaryV3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowDevicesSummaryV3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agentId": "value",
    "agentIds": [
      {}
    ],
    "azoneName": "value",
    "belongTo": "value",
    "clusterName": "value",
    "deployable": true,
    "deviceType": "value",
    "eip": "value",
    "installationStatus": "value",
    "ip": "value",
    "ips": [
      {}
    ],
    "mgmtIp": "value",
    "name": "value",
    "nativeId": "value",
    "nativeIds": [
      {}
    ],
    "osType": "value",
    "osVersion": "value",
    "regionId": "value",
    "regionIds": [
      {}
    ],
    "regionName": "value",
    "resourcePoolName": "value",
    "runningStatus": "value",
    "sn": "value",
    "sns": [
      {}
    ],
    "vdcName": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sortBy": "value",
    "sortOrder": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ShowDevicesSummaryV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "devices": [
    {
      "agentId": "c8b07c71-0b9c-320a-9a2e-8d56631a17b6",
      "agentInstallationStatus": "installed",
      "agentRunningStatus": "online",
      "azoneName": "az108.dc1.bms1",
      "clusterName": "cescloud",
      "createTime": 1704197643000,
      "deployable": true,
      "deviceType": "msvm",
      "eip": "192.168.101.121",
      "id": "1F661798DB8934DD98EFBDBD63000B27",
      "ip": "192.168.101.121;192.168.8.94",
      "mgmtIp": "192.168.101.121",
      "name": "APIGWZK-01",
      "nativeId": "c8b07c71-0b9c-320a-9a2e-8d56631a17b6",
      "osType": "EulerOS",
      "osVersion": "2.0SP11",
      "regionId": "cn-vt-1",
      "regionName": "beijing",
      "resourcePoolName": "OpenStack_cn-region-8",
      "sn": "HVCBB22C13804373",
      "vdcName": "vdc1"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
