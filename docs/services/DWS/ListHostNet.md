# ListHostNet

获取网卡状态。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/dms/net`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    optional    string    query    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --instance_name
    optional    string    query    **参数解释**：
    实例名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    不限制。
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DWS ListHostNet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListHostNet --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DWS ListHostNet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].virtual_cluster_id
    integer    **参数解释**：
    虚拟集群ID。
    **取值范围**：
    不涉及。
  [N].ctime
    integer    **参数解释**：
    查询时间。
    **取值范围**：
    不涉及。
  [N].host_id
    integer    **参数解释**：
    主机ID。
    **取值范围**：
    不涉及。
  [N].host_name
    string    **参数解释**：
    主机名称。
    **取值范围**：
    不涉及。
  [N].instance_name
    string    **参数解释**：
    实例名称。
    **取值范围**：
    不涉及。
  [N].up
    boolean    **参数解释**：
    网卡状态。
    **取值范围**：
    true：代表up。
    false：代表down。
  [N].speed
    integer    **参数解释**：
    网卡速度(Mbps)。
    **取值范围**：
    不涉及。
  [N].recv_packets
    integer    **参数解释**：
    接收包数(个)。
    **取值范围**：
    不涉及。
  [N].send_packets
    integer    **参数解释**：
    发送包数(个)。
    **取值范围**：
    不涉及。
  [N].recv_drop
    integer    **参数解释**：
    接收丢包数(个)。
    **取值范围**：
    不涉及。
  [N].recv_rate
    number    **参数解释**：
    接收速率(KB/s)。
    **取值范围**：
    不涉及。
  [N].send_rate
    number    **参数解释**：
    发送速率(KB/s)。
    **取值范围**：
    不涉及。
  [N].io_rate
    number    **参数解释**：
    网络速率(KB/s)。
    **取值范围**：
    不涉及。
  [N].interface_name
    string    **参数解释**：
    网卡名称。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "ctime": 1668071223000,
    "host_id": 34,
    "host_name": "host-172-16-11-62",
    "instance_name": "dms-test07-dws-cn-cn-1-1",
    "interface_name": "eth2",
    "io_rate": null,
    "recv_drop": 0,
    "recv_packets": 490595835,
    "recv_rate": 16.35,
    "send_packets": 533376765,
    "send_rate": 11.71,
    "speed": -1,
    "up": true,
    "virtual_cluster_id": 23
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
