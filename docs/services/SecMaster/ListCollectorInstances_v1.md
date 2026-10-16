# ListCollectorInstances

列出采集通道实例

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/channels/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --channel_id
    optional    string    query    采集通道ID
  --limit
    optional    integer    query    每页数量
  --node_id
    optional    string    query    节点ID
  --node_name
    optional    string    query    节点Name
  --offset
    optional    integer    query    第几页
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

1. 执行 `hcloud SecMaster ListCollectorInstances/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListCollectorInstances/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "channel_id": "value",
    "limit": 1,
    "node_id": "value",
    "node_name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud SecMaster ListCollectorInstances/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    计数
  records.[N].channel_name
    string    分组名称
  records.[N].config_status
    string    **参数解释**:
    采集通道配置状态
    - OK 完成
    - CHANGE 修改
    
    **约束限制**
    不涉及
    **取值范围**:
    - OK
    - CHANGE
    
    **默认值**
    不涉及
  records.[N].create_by
    string    Iam用户ID
  records.[N].mini_on_online
    boolean    是否在线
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
  records.[N].node_name
    string    分组名称
  records.[N].private_ip_address
    string    IP地址
  records.[N].public_ip_address
    string    IP地址
  records.[N].read_write.accept_count
    integer    数值
  records.[N].read_write.accept_rate
    integer    数值
  records.[N].read_write.channel_id
    string    UUID
  records.[N].read_write.channel_instance_count
    integer    采集通道实例的数量
  records.[N].read_write.heart_beat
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
  records.[N].read_write.heart_beat_time
    integer    最后一次接收到心跳信号的时间
  records.[N].read_write.latest_transmission_time
    string    最后一次传输的时间
  records.[N].read_write.minion_id
    string    UUID
  records.[N].read_write.send_count
    integer    数值
  records.[N].read_write.send_rate
    integer    数值
  records.[N].region
    string    地区
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "records": [
    {
      "channel_name": "test02",
      "config_status": "OK",
      "create_by": "393d3606d69f48cf91741b14be9306d0",
      "monitor": {
        "cpu_idle": "1.1710842E+8",
        "cpu_usage": "0.37406483",
        "disk_count": "190",
        "disk_usage": "9",
        "down_pps": "0.0",
        "health_status": "LOST_CONTACT",
        "heart_beat": "OFFLINE",
        "heart_beat_time": 1740557780000,
        "memory_cache": "3",
        "memory_count": "16",
        "memory_free": "13",
        "memory_shared": "1",
        "memory_usage": "1",
        "read_rate": "2.07",
        "up_pps": "0.0",
        "write_rate": "14.01"
      },
      "node_name": "ecs-z60055177-caijitest",
      "private_ip_address": "192.168.0.198",
      "public_ip_address": "192.168.0.198",
      "read_write": {
        "accept_count": 0,
        "accept_rate": 0,
        "channel_instance_count": 0,
        "heart_beat": "OFFLINE",
        "heart_beat_time": 0,
        "send_count": 0,
        "send_rate": 0
      },
      "region": "region_c"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
