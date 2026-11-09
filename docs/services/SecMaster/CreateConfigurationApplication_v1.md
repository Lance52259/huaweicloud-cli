# CreateConfigurationApplication

创建配置应用

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/components/{{component_id}}/configurations/application`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --component_id
    required    string    path    组件ID
  --workspace_id
    required    string    path    工作空间ID
  --configuration.[N].list.[N].file_type
    required    string    body    **参数解释**:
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
  --configuration.[N].list.[N].param.{*}
    required    string    body    参数
  --configuration.[N].config_status
    optional    string    body    **参数解释**:
    节点部署状态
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
  --configuration.[N].list.[N].file_name
    optional    string    body    文件名称
  --configuration.[N].list.[N].node_id
    optional    string    body    节点ID
  --configuration.[N].list.[N].type
    optional    string    body    **参数解释**:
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
  --configuration.[N].node_id
    optional    string    body    节点ID
  --configuration.[N].node_name
    optional    string    body    节点名称
  --configuration.[N].specification
    optional    string    body    规范
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateConfigurationApplication/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateConfigurationApplication/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "configuration": [
      {
        "config_status": "UN_SAVED",
        "list": [
          {
            "file_name": "string",
            "file_type": "JVM",
            "node_id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
            "param": {
              "{*}": "value"
            },
            "type": "HISTORY"
          }
        ],
        "node_id": "00000000-0000-0000-0000-000000000000",
        "node_name": "string",
        "specification": "string"
      }
    ]
  },
  "path": {
    "component_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster CreateConfigurationApplication/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apply_fail_list.[N].component_id
    string    组件id.
  apply_fail_list.[N].component_name
    string    组件名称
  apply_fail_list.[N].config_status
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
  apply_fail_list.[N].create_time
    integer    毫秒时间戳
  apply_fail_list.[N].fail_deploy_message
    string    部署失败的消息
  apply_fail_list.[N].ip_address
    string    IP地址
  apply_fail_list.[N].list.[N].component_id
    string    组件id.
  apply_fail_list.[N].list.[N].configuration_id
    string    配置ID
  apply_fail_list.[N].list.[N].file_name
    string    文件名称
  apply_fail_list.[N].list.[N].file_path
    string    文件路径
  apply_fail_list.[N].list.[N].file_type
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
  apply_fail_list.[N].list.[N].node_id
    string    节点ID
  apply_fail_list.[N].list.[N].param
    string    参数
  apply_fail_list.[N].list.[N].type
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
  apply_fail_list.[N].list.[N].version
    integer    版本
  apply_fail_list.[N].monitor.cpu_idle
    string    CPU 空闲时间的百分比
  apply_fail_list.[N].monitor.cpu_usage
    string    CPU 当前的使用率
  apply_fail_list.[N].monitor.disk_count
    string    系统中磁盘设备的数量
  apply_fail_list.[N].monitor.disk_usage
    string    当前磁盘空间使用量
  apply_fail_list.[N].monitor.down_pps
    string    下载数据包每秒数量
  apply_fail_list.[N].monitor.health_status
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
  apply_fail_list.[N].monitor.heart_beat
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
  apply_fail_list.[N].monitor.heart_beat_time
    integer    最后一次接收到心跳信号的时间
  apply_fail_list.[N].monitor.memory_cache
    string    缓存数据的内存大小
  apply_fail_list.[N].monitor.memory_count
    string    物理内存条数量
  apply_fail_list.[N].monitor.memory_free
    string    当前空闲的物理内存量
  apply_fail_list.[N].monitor.memory_shared
    string    多个进程共享使用的内存总量
  apply_fail_list.[N].monitor.memory_usage
    string    已使用的物理内存量
  apply_fail_list.[N].monitor.mini_on_online
    string    是否在线
  apply_fail_list.[N].monitor.read_rate
    string    磁盘读取速率
  apply_fail_list.[N].monitor.up_pps
    string    上传数据包每秒数量
  apply_fail_list.[N].monitor.write_rate
    string    磁盘写入速率
  apply_fail_list.[N].node_apply_fail_enum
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
  apply_fail_list.[N].node_expansion.custom_label
    string    自定义标签
  apply_fail_list.[N].node_expansion.data_center
    string    数据中心
  apply_fail_list.[N].node_expansion.description
    string    描述信息
  apply_fail_list.[N].node_expansion.maintainer
    string    维护人
  apply_fail_list.[N].node_expansion.network_plane
    string    网络平面
  apply_fail_list.[N].node_expansion.node_id
    string    UUID
  apply_fail_list.[N].node_id
    string    节点ID
  apply_fail_list.[N].node_name
    string    节点名称
  apply_fail_list.[N].private_ip_address
    string    IP地址
  apply_fail_list.[N].region
    string    地区
  apply_fail_list.[N].specification
    string    规范
  apply_fail_list.[N].vpc_endpoint_address
    string    VPC端点地址
  apply_fail_list.[N].vpc_endpoint_id
    string    VPC端点ID
  apply_success_list.[N].component_id
    string    组件id.
  apply_success_list.[N].component_name
    string    组件名称
  apply_success_list.[N].config_status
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
  apply_success_list.[N].create_time
    integer    毫秒时间戳
  apply_success_list.[N].fail_deploy_message
    string    部署失败的消息
  apply_success_list.[N].ip_address
    string    IP地址
  apply_success_list.[N].list.[N].component_id
    string    组件id.
  apply_success_list.[N].list.[N].configuration_id
    string    配置ID
  apply_success_list.[N].list.[N].file_name
    string    文件名称
  apply_success_list.[N].list.[N].file_path
    string    文件路径
  apply_success_list.[N].list.[N].file_type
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
  apply_success_list.[N].list.[N].node_id
    string    节点ID
  apply_success_list.[N].list.[N].param
    string    参数
  apply_success_list.[N].list.[N].type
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
  apply_success_list.[N].list.[N].version
    integer    版本
  apply_success_list.[N].monitor.cpu_idle
    string    CPU 空闲时间的百分比
  apply_success_list.[N].monitor.cpu_usage
    string    CPU 当前的使用率
  apply_success_list.[N].monitor.disk_count
    string    系统中磁盘设备的数量
  apply_success_list.[N].monitor.disk_usage
    string    当前磁盘空间使用量
  apply_success_list.[N].monitor.down_pps
    string    下载数据包每秒数量
  apply_success_list.[N].monitor.health_status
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
  apply_success_list.[N].monitor.heart_beat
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
  apply_success_list.[N].monitor.heart_beat_time
    integer    最后一次接收到心跳信号的时间
  apply_success_list.[N].monitor.memory_cache
    string    缓存数据的内存大小
  apply_success_list.[N].monitor.memory_count
    string    物理内存条数量
  apply_success_list.[N].monitor.memory_free
    string    当前空闲的物理内存量
  apply_success_list.[N].monitor.memory_shared
    string    多个进程共享使用的内存总量
  apply_success_list.[N].monitor.memory_usage
    string    已使用的物理内存量
  apply_success_list.[N].monitor.mini_on_online
    string    是否在线
  apply_success_list.[N].monitor.read_rate
    string    磁盘读取速率
  apply_success_list.[N].monitor.up_pps
    string    上传数据包每秒数量
  apply_success_list.[N].monitor.write_rate
    string    磁盘写入速率
  apply_success_list.[N].node_apply_fail_enum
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
  apply_success_list.[N].node_expansion.custom_label
    string    自定义标签
  apply_success_list.[N].node_expansion.data_center
    string    数据中心
  apply_success_list.[N].node_expansion.description
    string    描述信息
  apply_success_list.[N].node_expansion.maintainer
    string    维护人
  apply_success_list.[N].node_expansion.network_plane
    string    网络平面
  apply_success_list.[N].node_expansion.node_id
    string    UUID
  apply_success_list.[N].node_id
    string    节点ID
  apply_success_list.[N].node_name
    string    节点名称
  apply_success_list.[N].private_ip_address
    string    IP地址
  apply_success_list.[N].region
    string    地区
  apply_success_list.[N].specification
    string    规范
  apply_success_list.[N].vpc_endpoint_address
    string    VPC端点地址
  apply_success_list.[N].vpc_endpoint_id
    string    VPC端点ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apply_success_list": [
    {
      "component_id": "1603635xxx1444",
      "component_name": "logstash",
      "config_status": "SAVE_AND_UN_APPLY",
      "create_time": 1756351117715,
      "node_id": "a3478ad5xxxbf7a",
      "node_name": "ecs-6xx9",
      "specification": "2U|4G|100G"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
