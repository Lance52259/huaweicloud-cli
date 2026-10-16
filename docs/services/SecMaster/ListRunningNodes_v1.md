# ListRunningNodes

列出运行中节点

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/components/{{component_id}}/running-nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --component_id
    required    string    path    组件ID
  --workspace_id
    required    string    path    工作空间ID
  --limit
    optional    integer    query    每页数量
  --node_id
    optional    string    query    节点ID
  --node_name
    optional    string    query    节点名称
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --sort_dir
    optional    string    query    排序顺序，支持 `ASC` 或 `DESC`。
  --sort_key
    optional    string    query    按照属性排序。
```

## 请求示例

1. 执行 `hcloud SecMaster ListRunningNodes/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListRunningNodes/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "component_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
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
hcloud SecMaster ListRunningNodes/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    运行中节点数量
  records.[N].component_id
    string    组件id.
  records.[N].component_name
    string    组件名称
  records.[N].config_status
    string    **参数解释**:
    节点配置状态
    - UN_SAVED 待保存
    - SAVE_AND_UN_APPLY 待应用
    - MOVE_AND_UN_APPLY 待移除
    - APPLYING 应用中
    - FAIL_APPLY 应用失败
    - APPLIED 应用完成
    
    **约束限制**
    不涉及
    **取值范围**:
    - UN_SAVED
    - SAVE_AND_UN_APPLY
    - MOVE_AND_UN_APPLY
    - APPLYING
    - FAIL_APPLY
    - APPLIED
    
    **默认值**
    不涉及
  records.[N].create_time
    integer    毫秒时间戳
  records.[N].fail_deploy_message
    string    部署失败的消息
  records.[N].ip_address
    string    IP地址
  records.[N].list.[N].component_id
    string    组件id.
  records.[N].list.[N].configuration_id
    string    配置ID
  records.[N].list.[N].file_name
    string    文件名称
  records.[N].list.[N].file_path
    string    文件路径
  records.[N].list.[N].file_type
    string    **参数解释**:
    文件类型
    - JVM JVM配置文件类型
    - LOG4J2 Log4j2日志配置文件类型
    - YML YAML配置文件类型
    
    **约束限制**
    不涉及
    **取值范围**:
    - JVM
    - LOG4J2
    - YML 
    
    **默认值**
    不涉及
  records.[N].list.[N].node_id
    string    节点ID
  records.[N].list.[N].param
    string    参数
  records.[N].list.[N].type
    string    **参数解释**:
    配置类型
    - HISTORY 历史版本
    - CURRENT_SAVE 当前保存
    - CURRENT_APPLY 当前使用
    
    **约束限制**
    不涉及
    **取值范围**:
    - HISTORY
    - CURRENT_SAVE
    - CURRENT_APPLY
    
    **默认值**
    不涉及
  records.[N].list.[N].version
    integer    版本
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
  records.[N].node_apply_fail_enum
    string    **参数解释**:
    节点应用成功与否状态、原因
    - COLLECTOR_USE 采集器使用中，无法移除
    - NODE_OFFLINE 节点失联状态，无法应用
    
    **约束限制**
    不涉及
    **取值范围**:
    - COLLECTOR_USE
    - NODE_OFFLINE
    
    **默认值**
    不涉及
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
    string    节点ID
  records.[N].node_name
    string    节点名称
  records.[N].private_ip_address
    string    IP地址
  records.[N].region
    string    地区
  records.[N].specification
    string    规范
  records.[N].vpc_endpoint_address
    string    VPC端点地址
  records.[N].vpc_endpoint_id
    string    VPC端点ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "records": [
    {
      "component_id": "1603635xxx1444",
      "component_name": "logstash",
      "config_status": "APPLIED",
      "create_time": 1768550588077,
      "ip_address": "192.x.x.x",
      "monitor": {
        "cpu_idle": "5626052.0",
        "cpu_usage": "2.5125628",
        "disk_count": "140",
        "disk_usage": "13",
        "down_pps": "0.0",
        "health_status": "LOST_CONTACT",
        "heart_beat": "OFFLINE",
        "heart_beat_time": 1769393085637,
        "memory_cache": "1",
        "memory_count": "4",
        "memory_free": "1",
        "memory_shared": "1",
        "memory_usage": "2",
        "read_rate": "0.0",
        "up_pps": "0.0",
        "write_rate": "0.0"
      },
      "node_id": "9c77d412xxx89d2",
      "node_name": "ecs-5968-isap",
      "private_ip_address": "192.x.x.x",
      "region": "region_c",
      "specification": "2U|4G|140G",
      "vpc_endpoint_address": "192.x.x.x",
      "vpc_endpoint_id": "f6ddf86cxxx3db2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
