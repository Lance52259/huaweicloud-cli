# DeleteNode

删除节点

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --delete_ids.[N]
    required    array<string>    body    节点ID
```

## 请求示例

1. 执行 `hcloud SecMaster DeleteNode/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster DeleteNode/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "delete_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster DeleteNode/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  delete_fail_list.[N].create_by
    string    Iam用户ID
  delete_fail_list.[N].create_time
    integer    毫秒时间戳
  delete_fail_list.[N].description.error_code
    string    错误码
  delete_fail_list.[N].description.error_msg
    string    错误描述
  delete_fail_list.[N].device_type
    string    设备类型
  delete_fail_list.[N].ip_address
    string    IP地址
  delete_fail_list.[N].monitor.cpu_idle
    string    CPU 空闲时间的百分比
  delete_fail_list.[N].monitor.cpu_usage
    string    CPU 当前的使用率
  delete_fail_list.[N].monitor.disk_count
    string    系统中磁盘设备的数量
  delete_fail_list.[N].monitor.disk_usage
    string    当前磁盘空间使用量
  delete_fail_list.[N].monitor.down_pps
    string    下载数据包每秒数量
  delete_fail_list.[N].monitor.health_status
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
  delete_fail_list.[N].monitor.heart_beat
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
  delete_fail_list.[N].monitor.heart_beat_time
    integer    最后一次接收到心跳信号的时间
  delete_fail_list.[N].monitor.memory_cache
    string    缓存数据的内存大小
  delete_fail_list.[N].monitor.memory_count
    string    物理内存条数量
  delete_fail_list.[N].monitor.memory_free
    string    当前空闲的物理内存量
  delete_fail_list.[N].monitor.memory_shared
    string    多个进程共享使用的内存总量
  delete_fail_list.[N].monitor.memory_usage
    string    已使用的物理内存量
  delete_fail_list.[N].monitor.mini_on_online
    string    是否在线
  delete_fail_list.[N].monitor.read_rate
    string    磁盘读取速率
  delete_fail_list.[N].monitor.up_pps
    string    上传数据包每秒数量
  delete_fail_list.[N].monitor.write_rate
    string    磁盘写入速率
  delete_fail_list.[N].node_expansion.custom_label
    string    自定义标签
  delete_fail_list.[N].node_expansion.data_center
    string    数据中心
  delete_fail_list.[N].node_expansion.description
    string    描述信息
  delete_fail_list.[N].node_expansion.maintainer
    string    维护人
  delete_fail_list.[N].node_expansion.network_plane
    string    网络平面
  delete_fail_list.[N].node_expansion.node_id
    string    UUID
  delete_fail_list.[N].node_id
    string    UUID
  delete_fail_list.[N].node_name
    string    所属租户名称
  delete_fail_list.[N].os_type
    string    操作系统类型
  delete_fail_list.[N].private_ip_address
    string    IP地址
  delete_fail_list.[N].region
    string    区域
  delete_fail_list.[N].specification
    string    规格
  delete_fail_list.[N].subnet_id
    string    子网ID
  delete_fail_list.[N].update_time
    integer    毫秒时间戳
  delete_fail_list.[N].vpc_endpoint_address
    string    Vpc 端点地址
  delete_fail_list.[N].vpc_endpoint_id
    string    Vpc 端点ID
  delete_fail_list.[N].vpc_id
    string    UUID
  delete_fail_list.[N].vpcep_service_ip
    string    IP地址
  delete_success_list.[N].create_by
    string    Iam用户ID
  delete_success_list.[N].create_time
    integer    毫秒时间戳
  delete_success_list.[N].description.error_code
    string    错误码
  delete_success_list.[N].description.error_msg
    string    错误描述
  delete_success_list.[N].device_type
    string    设备类型
  delete_success_list.[N].ip_address
    string    IP地址
  delete_success_list.[N].monitor.cpu_idle
    string    CPU 空闲时间的百分比
  delete_success_list.[N].monitor.cpu_usage
    string    CPU 当前的使用率
  delete_success_list.[N].monitor.disk_count
    string    系统中磁盘设备的数量
  delete_success_list.[N].monitor.disk_usage
    string    当前磁盘空间使用量
  delete_success_list.[N].monitor.down_pps
    string    下载数据包每秒数量
  delete_success_list.[N].monitor.health_status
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
  delete_success_list.[N].monitor.heart_beat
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
  delete_success_list.[N].monitor.heart_beat_time
    integer    最后一次接收到心跳信号的时间
  delete_success_list.[N].monitor.memory_cache
    string    缓存数据的内存大小
  delete_success_list.[N].monitor.memory_count
    string    物理内存条数量
  delete_success_list.[N].monitor.memory_free
    string    当前空闲的物理内存量
  delete_success_list.[N].monitor.memory_shared
    string    多个进程共享使用的内存总量
  delete_success_list.[N].monitor.memory_usage
    string    已使用的物理内存量
  delete_success_list.[N].monitor.mini_on_online
    string    是否在线
  delete_success_list.[N].monitor.read_rate
    string    磁盘读取速率
  delete_success_list.[N].monitor.up_pps
    string    上传数据包每秒数量
  delete_success_list.[N].monitor.write_rate
    string    磁盘写入速率
  delete_success_list.[N].node_expansion.custom_label
    string    自定义标签
  delete_success_list.[N].node_expansion.data_center
    string    数据中心
  delete_success_list.[N].node_expansion.description
    string    描述信息
  delete_success_list.[N].node_expansion.maintainer
    string    维护人
  delete_success_list.[N].node_expansion.network_plane
    string    网络平面
  delete_success_list.[N].node_expansion.node_id
    string    UUID
  delete_success_list.[N].node_id
    string    UUID
  delete_success_list.[N].node_name
    string    所属租户名称
  delete_success_list.[N].os_type
    string    操作系统类型
  delete_success_list.[N].private_ip_address
    string    IP地址
  delete_success_list.[N].region
    string    区域
  delete_success_list.[N].specification
    string    规格
  delete_success_list.[N].subnet_id
    string    子网ID
  delete_success_list.[N].update_time
    integer    毫秒时间戳
  delete_success_list.[N].vpc_endpoint_address
    string    Vpc 端点地址
  delete_success_list.[N].vpc_endpoint_id
    string    Vpc 端点ID
  delete_success_list.[N].vpc_id
    string    UUID
  delete_success_list.[N].vpcep_service_ip
    string    IP地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
