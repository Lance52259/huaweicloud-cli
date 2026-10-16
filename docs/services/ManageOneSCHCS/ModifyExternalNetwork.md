# ModifyExternalNetwork

修改外部网络。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/orchestration/v3.0/fcvpc/external-networks/{{network_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --network_id
    required    string    path    外部网络ID。
  --cloud_infra_id
    required    string    body    云资源池ID。
  --name
    required    string    body    网络名称。
  --description
    optional    string    body    网络描述。
  --ip_bcst_suppress
    optional    integer    body    设置广播抑制带宽，可选，默认值为0，表示不设置广播抑制带宽，设置的情况下，范围为[1,5000]pps。
    SRIOV交换模式场景不支持
  --ipv4_primary_dns
    optional    string    body    IPv4协议的首选DNS服务器信息。
  --ipv4_second_dns
    optional    string    body    IPv4协议的备选DNS服务器信息。
  --ipv4_subnet.allocation_pools.[N].end
    optional    string    body    结束IP地址。
  --ipv4_subnet.allocation_pools.[N].start
    optional    string    body    起始IP地址。
  --ipv6_primary_dns
    optional    string    body    IPv6协议的首选DNS服务器信息。
  --ipv6_second_dns
    optional    string    body    IPv6协议的备选DNS服务器信息。
  --ipv6_subnet.allocation_pools.[N].end
    optional    string    body    结束IP地址。
  --ipv6_subnet.allocation_pools.[N].start
    optional    string    body    起始IP地址。
  --is_calc_tcp_check_sum
    optional    boolean    body    是否设置填充TCP校验和，true：设置填充TCP校验和，false：不设置填充TCP校验和，可选，默认值为false。
    SRIOV、用户态交换模式场景不支持
  --is_dhcp_isolation
    optional    boolean    body    是否设置DHCP隔离，true：设置DHCP隔离，false：不设置DHCP隔离，可选，默认值为false。
    SRIOV交换模式场景不支持
  --is_ip_mac_bind
    optional    boolean    body    是否设置该端口组内的虚拟机的IP地址与MAC地址绑定，true：设置IP地址与MAC地址绑定，false：不设置IP地址与MAC地址绑定，可选，默认值为false。
    SRIOV、用户态交换模式场景不支持
  --priority
    optional    integer    body    发送优先级（2~7），可选，优先级越小表示调度越快
    1）priority默认值为7。
    2）只有选择txLimit时，priority默认值才生效。
    SRIOV、用户态交换模式场景不支持
  --rx_burst_size
    optional    integer    body    接收突发大小（Mbits），可选，范围：1-10000Mbits。
    1）只有选择了rxLimit，才能选择rxBurstSize字段。
    2）rxBurstSize默认值大小等于rxPeakLimit。
    （如峰值带宽100Mbps，突发大小缺省为100Mbits）
    SRIOV场景不支持
  --rx_limit
    optional    integer    body    接收平均带宽(Mbps) ，可选 范围：1 – 网卡最大速率（10 * 1000）。
    SRIOV场景不支持
  --rx_peak_limit
    optional    integer    body    接收峰值带宽（Mbps），可选，范围：rxLimit– 网卡最大速率（10 * 1000）。
    1）只有选择了rxLimit，才能选择rxPeakLimit字段。
    2）rxPeakLimit的默认值是rxLimit。
    SRIOV场景不支持
  --tx_burst_size
    optional    integer    body    发送突发大小（Mbits），可选，范围：1-10000Mbits。
    1）只有选择了txLimit，才能选择txBurstSize字段。
    2）txBurstSize默认值大小等于txPeakLimit。
    （如峰值带宽100Mbps，突发大小缺省为100Mbits）
    SRIOV场景不支持
  --tx_limit
    optional    integer    body    发送平均带宽；(Mbps,) ，可选 范围：1 – 网卡最大速率（10 * 1000）
    如果已选择priority，则为必选
  --tx_peak_limit
    optional    integer    body    发送峰值带宽（Mbps），可选，范围：txLimit– 网卡最大速率（10 * 1000）。
    1）只有选择了txLimit，才能选择txPeakLimit字段。
    2）txPeakLimit的默认值是txLimit。
    SRIOV场景不支持
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ModifyExternalNetwork --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyExternalNetwork --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "description": "value",
    "ip_bcst_suppress": 1,
    "ipv4_primary_dns": "value",
    "ipv4_second_dns": "value",
    "ipv4_subnet": {
      "allocation_pools": [
        {
          "end": "value",
          "start": "value"
        }
      ]
    },
    "ipv6_primary_dns": "value",
    "ipv6_second_dns": "value",
    "ipv6_subnet": {
      "allocation_pools": [
        {
          "end": "value",
          "start": "value"
        }
      ]
    },
    "is_calc_tcp_check_sum": true,
    "is_dhcp_isolation": true,
    "is_ip_mac_bind": true,
    "name": "value",
    "priority": 1,
    "rx_burst_size": 1,
    "rx_limit": 1,
    "rx_peak_limit": 1,
    "tx_burst_size": 1,
    "tx_limit": 1,
    "tx_peak_limit": 1
  },
  "path": {
    "network_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyExternalNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "network_id": "30000000223",
  "task_id": "5e36b994-fa91-4ae8-b177-483074c04b35"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
