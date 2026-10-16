# ListLogicalClusterRings

查询逻辑集群可用环节点信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/logical-clusters/rings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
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
    10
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

```bash
hcloud DWS ListLogicalClusterRings --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster_rings.[N].ring_hosts.[N].host_name
    string    **参数解释**：
    主机名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  cluster_rings.[N].ring_hosts.[N].back_ip
    string    **参数解释**：
    后端IP地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  cluster_rings.[N].ring_hosts.[N].cpu_cores
    integer    **参数解释**：
    主机CPU核数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  cluster_rings.[N].ring_hosts.[N].memory
    number    **参数解释**：
    主机内存。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  cluster_rings.[N].ring_hosts.[N].disk_size
    number    **参数解释**：
    主机磁盘大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  count
    integer    **参数解释**：
    集群环数量。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_rings": [
    {
      "ring_hosts": [
        {
          "back_ip": "172.16.73.90",
          "cpu_cores": 8,
          "disk_size": 800,
          "host_name": "host-172-16-20-246",
          "memory": 32
        },
        {
          "back_ip": "172.16.123.5",
          "cpu_cores": 8,
          "disk_size": 800,
          "host_name": "host-172-16-4-26",
          "memory": 32
        },
        {
          "back_ip": "172.16.92.175",
          "cpu_cores": 8,
          "disk_size": 800,
          "host_name": "host-172-16-43-90",
          "memory": 32
        }
      ]
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
