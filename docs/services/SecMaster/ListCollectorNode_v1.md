# ListCollectorNode

列出采集节点

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --health_status
    optional    string    query    **参数解释**:
    节点的健康状态
    - NORMAL 正常
    - ANOMALIES 异常
    - FAULTS 故障
    - LOST_CONTACT 失联
    
    **约束限制**
    不涉及
    **取值范围**:
    - NORMAL
    - ANOMALIES
    - FAULTS
    - LOST_CONTACT
    
    **默认值**
    不涉及
  --ip_address
    optional    string    query    IP地址
  --limit
    optional    integer    query    每页数量
  --node_id
    optional    string    query    节点ID
  --node_name
    optional    string    query    节点名称
  --offset
    optional    integer    query    第几页
  --region
    optional    string    query    地区
  --sort_dir
    optional    string    query    **参数解释**:
    目录排序
    - asc 升序排列
    - desc 降序排列
    
    **约束限制**
    不涉及
    **取值范围**:
    - asc
    - desc
    
    **默认值**
    不涉及
  --sort_key
    optional    string    query    排序字段
```

## 请求示例

1. 执行 `hcloud SecMaster ListCollectorNode/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListCollectorNode/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "health_status": "value",
    "ip_address": "value",
    "limit": 1,
    "node_id": "value",
    "node_name": "value",
    "offset": 1,
    "region": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud SecMaster ListCollectorNode/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    计数
  records.[N].channel_instance_refer_count
    integer    数值
  records.[N].create_by
    string    Iam用户ID
  records.[N].custom_label
    string    自定义标签
  records.[N].description
    string    描述信息
  records.[N].device_type
    string    设备类型
  records.[N].ip_address
    string    IP地址
  records.[N].monitor.cpu_idle
    string    CPU 空闲时间的百分比
  records.[N].monitor.cpu_usage
    string    CPU 当前的使用率
  records.[N].monitor.disk_count
    string    系统中磁盘设备的数量
  records.[N].monitor.disk_usage
    string    当前磁盘空间使用量
  records.[N].monitor.down_pps
    string    下载数据包每秒数量
  records.[N].monitor.health_status
    string    **参数解释**:
    节点的健康状态
    - NORMAL 正常
    - ANOMALIES 异常
    - FAULTS 故障
    - LOST_CONTACT 失联
    
    **约束限制**
    不涉及
    **取值范围**:
    - NORMAL
    - ANOMALIES
    - FAULTS
    - LOST_CONTACT
    
    **默认值**
    不涉及
  records.[N].monitor.heart_beat
    string    **参数解释**:
    节点是否成功收到心跳信号
    - ONLINE 在线
    - OFFLINE 离线
    
    **约束限制**
    不涉及
    **取值范围**:
    - ONLINE
    - OFFLINE
    
    **默认值**
    不涉及
  records.[N].monitor.heart_beat_time
    integer    最后一次接收到心跳信号的时间
  records.[N].monitor.memory_cache
    string    缓存数据的内存大小
  records.[N].monitor.memory_count
    string    物理内存条数量
  records.[N].monitor.memory_free
    string    当前空闲的物理内存量
  records.[N].monitor.memory_shared
    string    多个进程共享使用的内存总量
  records.[N].monitor.memory_usage
    string    已使用的物理内存量
  records.[N].monitor.mini_on_online
    string    是否在线
  records.[N].monitor.read_rate
    string    磁盘读取速率
  records.[N].monitor.up_pps
    string    上传数据包每秒数量
  records.[N].monitor.write_rate
    string    磁盘写入速率
  records.[N].node_expansion.custom_label
    string    自定义标签
  records.[N].node_expansion.data_center
    string    数据中心
  records.[N].node_expansion.description
    string    描述信息
  records.[N].node_expansion.maintainer
    string    维护人
  records.[N].node_expansion.network_plane
    string    网络平面
  records.[N].node_expansion.node_id
    string    UUID
  records.[N].node_id
    string    UUID
  records.[N].node_name
    string    所属租户名称
  records.[N].os_type
    string    操作系统类型
  records.[N].private_ip_address
    string    IP地址
  records.[N].project_id
    string    项目ID
  records.[N].region
    string    区域
  records.[N].specification
    string    规格
  records.[N].update_time
    integer    毫秒时间戳
  records.[N].vpc_endpoint_address
    string    Vpc 端点地址
  records.[N].vpc_endpoint_id
    string    Vpc 端点ID
  records.[N].vpc_id
    string    UUID
  records.[N].workspace_id
    string    工作空间ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "records": [
    {
      "channel_instance_refer_count": 1,
      "ip_address": "8fc31805-f59c-4e1c-8ce9-cd0b0f08e4ec",
      "monitor": {
        "cpu_idle": "0",
        "cpu_usage": "0",
        "disk_count": "0",
        "disk_usage": "0",
        "down_pps": "0",
        "health_status": "LOST_CONTACT",
        "heart_beat": "OFFLINE",
        "heart_beat_time": 0,
        "memory_cache": "0",
        "memory_count": "0",
        "memory_free": "0",
        "memory_shared": "0",
        "memory_usage": "0",
        "read_rate": "0",
        "up_pps": "0",
        "write_rate": "0"
      },
      "node_expansion": {
        "data_center": "test",
        "network_plane": "37cf3665-bfd0-4fe7-ab3d-deeadcff5e50"
      },
      "node_id": "95cf3f44fd144595b84c5957fde4d739",
      "node_name": "ecs-secmaster-poc",
      "private_ip_address": "192.168.0.70",
      "region": "region_c",
      "specification": "4U|7G|100G",
      "vpc_endpoint_address": "X.X.X.X",
      "vpc_endpoint_id": "e2cded91-ddd0-4abc-8f0e-046a3e523e70"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
