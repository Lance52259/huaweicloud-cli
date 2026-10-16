# BatchCreateSharedBandwidths

批量创建共享带宽。

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`POST /v2.0/{{project_id}}/batch-bandwidths`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bandwidth.count
    required    integer    body    取值范围：正整数
     功能说明：批创的共享带宽的个数
     说明： 如果传入的参数为小数（如 2.2）或者字符类型（如“2”），会自动强制转换为整数。
  --bandwidth.name
    required    string    body    取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
     功能说明：带宽名称
  --bandwidth.size
    required    integer    body    功能说明：带宽大小。共享带宽的大小有最小值限制，默认为2M，可能因局点不同而不同。
     取值范围：默认5Mbit/s~2000Mbit/s（具体范围以各区域配置为准，请参见控制台对应页面显示）。
     注意：调整带宽时的最小单位会根据带宽范围不同存在差异。
     小于等于300Mbit/s：默认最小单位为1Mbit/s。
     300Mbit/s~1000Mbit/s：默认最小单位为50Mbit/s。
     大于1000Mbit/s：默认最小单位为500Mbit/s。
  --bandwidth.public_border_group
    optional    string    body    功能说明：表示中心站点资源或者边缘站点资源
    取值范围： center、边缘站点名称
    约束：共享带宽只能插入与该字段相同的publicip
```

## 请求示例

1. 执行 `hcloud EIP BatchCreateSharedBandwidths/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP BatchCreateSharedBandwidths/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandwidth": {
      "count": 1,
      "name": "value",
      "public_border_group": "value",
      "size": 1
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EIP BatchCreateSharedBandwidths/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bandwidths.[N].bandwidth_type
    string    功能说明：带宽类型，共享带宽默认为share。
     取值范围：share，bgp，telcom，sbgp等。
     share：共享带宽
     bgp：动态bgp
     telcom ：联通
     sbgp：静态bgp
  bandwidths.[N].billing_info
    string    功能说明：账单信息
     如果billing_info不为空，说明是包周期的带宽
  bandwidths.[N].charge_mode
    string    功能说明：按流量计费,按带宽计费还是按增强型95计费。
     取值范围：bandwidth，traffic，95peak_plus(按增强型95计费)不返回或者为空时表示是bandwidth。
     约束：只有共享带宽支持95peak_plus（按增强型95计费），按增强型95计费时需要指定保底百分比，默认是20%。
  bandwidths.[N].id
    string    功能说明：带宽唯一标识
  bandwidths.[N].name
    string    功能说明：带宽名称
     取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  bandwidths.[N].publicip_info.[N].publicip_address
    string    功能说明：弹性公网IP或者IPv6端口的地址
  bandwidths.[N].publicip_info.[N].publicip_id
    string    功能说明：带宽对应的弹性公网IP或者IPv6端口的唯一标识
  bandwidths.[N].publicip_info.[N].publicip_type
    string    功能说明：弹性公网IP或者IPv6端口的类型
     取值范围：5_telcom（电信），5_union（联通），5_bgp（全动态BGP），5_sbgp（静态BGP），5_ipv6
     东北-大连：5_telcom、5_union
     华南-广州：5_bgp、5_sbgp
     华东-上海二：5_bgp、5_sbgp
     华北-北京一：5_bgp、5_sbgp、5_ipv6
     亚太-香港：5_bgp
     亚太-曼谷：5_bgp
     亚太-新加坡：5_bgp
     非洲-约翰内斯堡：5_bgp
     西南-贵阳一：5_bgp、5_sbgp
     华北-北京四：5_bgp、5_sbgp
     约束：必须是系统具体支持的类型
  bandwidths.[N].publicip_info.[N].publicipv6_address
    string    功能说明：IPv4时无此字段，IPv6时为申请到的弹性公网IP地址
  bandwidths.[N].publicip_info.[N].ip_version
    integer    IP版本信息
     取值范围：
     4：IPv4
     6：IPv6
  bandwidths.[N].share_type
    string    功能说明：带宽类型，标识是否是共享带宽
     取值范围：WHOLE，PER
     WHOLE表示共享带宽；PER，表示独享带宽
  bandwidths.[N].size
    integer    功能说明：带宽大小
     取值范围：默认5Mbit/s~2000Mbit/s（具体范围以各区域配置为准，请参见控制台对应页面显示）。
  bandwidths.[N].tenant_id
    string    功能说明：用户所属租户ID
  bandwidths.[N].status
    string    功能说明：带宽的状态
     取值范围：
     FREEZED：冻结
     NORMAL：正常
  bandwidths.[N].public_border_group
    string    功能说明：表示中心站点资源或者边缘站点资源
    取值范围： center、边缘站点名称
    约束：共享带宽只能插入与该字段相同的publicip
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidths": [
    {
      "bandwidth_type": "share",
      "billing_info": "CS1712121146TSQOJ:0616e2a5dc9f4985ba52ea8c0c7e273c:southchina:35f2b308f5d64441a6fa7999fbcd4321",
      "charge_mode": "bandwidth",
      "id": "3fa5b383-5a73-4dcb-a314-c6128546d855",
      "name": "bandwidth123",
      "publicip_info": [],
      "share_type": "WHOLE",
      "size": 10,
      "status": "NORMAL",
      "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c"
    },
    {
      "bandwidth_type": "share",
      "billing_info": "CS1712121146TSQOJ:0616e2a5dc9f4985ba52ea8c0c7e273c:southchina:35f2b308f5d64441a6fa7999fbcd4321",
      "charge_mode": "bandwidth",
      "id": "d91b0028-6f6b-4478-808a-297b75b6812a",
      "name": "bandwidth123",
      "publicip_info": [],
      "share_type": "WHOLE",
      "size": 10,
      "status": "NORMAL",
      "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
