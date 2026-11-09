# CreateInspectionJob

创建巡检作业功能允许用户根据需求创建标准巡检或深度巡检任务，支持对集群或节点进行巡检。该功能适用于需要定期检查集群或节点健康状态、排查潜在问题或在部署新服务前进行全面检查的场景。使用此功能前，请确保您具备创建巡检作业的权限，并提供有效的巡检对象ID。成功创建后，巡检任务将被下发，收集主机配置和状态、NPU驱动配置和状态、网络状态等信息，并进行AICore压测、HBM压测等。巡检结果将存储在指定位置，供后续查询和分析。若权限不足、巡检对象ID无效或系统内部出现错误，将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/brain/inspection-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    **参数解释**：巡检作业名称。
    **约束限制**：不涉及。
    **取值范围**：只允许输入长度为 1 到 64 位由数字、中文、英文、下划线（_）或中划线（-）组成的字符。
    **默认取值**：不涉及。
  --types.[N]
    required    array<string>    body    **参数解释**：巡检类型。
    **取值范围**：
      - STANDARD：标准巡检
      - DEEP：深度巡检
  --description
    optional    string    body    **参数解释**：添加的对作业的描述。
    **约束限制**：不涉及。
    **取值范围**：字符串,长度为0到256之间。
    **默认取值**：
  --diagnosis_object
    optional    string    body    - **参数解释**：诊断对象。
    - **约束限制**：不涉及。
    - **取值范围**：
      - TRAIN_JOB：作业诊断，诊断指定的训练作业
      - TENANT_POOL：资源池诊断，包括物理资源池和逻辑资源池，nodes必填，诊断指定的节点
      - LITE_SERVER_SINGLE：轻量算力节点——单节点诊断，node_ids必填，诊断指定单节点
      - LITE_SERVER_SUPER：轻量算力节点——超节点诊断，node_ids必填，诊断指定超节点下的子节点
    - **默认取值**：不涉及。
  --exclude_node_ids.[N]
    optional    array<string>    body    **参数解释**：节点id。
    **约束限制**：不涉及。
    **取值范围**：长度为[1,64]的英文字符、数字、下划线(_)和中划线(-)的组合。
    **默认取值**：不涉及。
  --exclude_nodes.[N]
    optional    array<string>    body    **参数解释**：巡检对象，节点名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --item_configs.[N].external_param.group_size
    optional    integer    body    is_divide取值为true时生效，表示分组多机HCCL测试时每组大小
  --item_configs.[N].external_param.is_divide
    optional    boolean    body    是否开启分组多机HCCL测试
  --item_configs.[N].external_param.stress_count
    optional    integer    body    item_type取值为DEEP_AI_CORE时生效，表示Ai Core压测项的压测轮次
  --item_configs.[N].external_param.stress_time
    optional    integer    body    item_type取值为DEEP_HBM时生效，表示HBM压测项的秒级压测时长
  --item_configs.[N].interval_time
    optional    integer    body    **参数解释**：执行轮次时间间隔。
    **约束限制**：不涉及。
    **取值范围**：[0,100000]。
    **默认取值**：不涉及。
  --item_configs.[N].item_type
    optional    string    body    **参数解释**：巡检检查项类型。
    **约束限制**：不涉及。
    **取值范围**：
      - OS_CPU_USAGE 主机CPU利用率
      - OS_MEMORY_USED 主机DDR利用率
      - OS_IOSTAT_USED 主机IOStat利用率
      - OS_PROCESS_INFO 主机进程状态
      - OS_DISK_USAGE 磁盘空间使用率
      - OS_NVIDIA_DRIVER_VERSION Nvidia驱动版本
      - OS_GPU_MODEL GPU型号
      - OS_VRAM_TOTAL_MIB 显存容量
      - OS_CUDA_VERSION CUDA版本
      - OS_CUDA_TOOLKIT_VERSION CUDA工具包版本
      - OS_DOCKER_VERSION Docker版本
      - OS_DOCKER_STORAGE_DRIVER Docker存储驱动
      - OS_DOCKER_BACKING_FILESYSTEM Docker底层文件系统
      - OS_CONTAINERD_VERSION Containerd版本
      - OS_CPU_ARCHITECTURE CPU处理器架构
      - OS_CPU_PROCESSORS CPU逻辑处理器数量
      - OS_KERNEL_WATCHDOG_THRESH watchdog阈值
      - OS_MEMORY_DEVICES 内存条数量
      - OS_MEMORY_TOTAL_KB 内存总量
      - OS_MEMORY_AVAILABLE_KB 内存可用量
      - OS_ANON_HUGE_PAGE_KB 透明大页大小
      - OS_NET_CORE_SOMAXCONN Socket最大连接数
      - OS_DUMMY_NET_CARDS Dummy网卡数量
      - OS_VERSION 主机OS版本
      - OS_HUGE_PAGE 主机透明大页
      - NPU_VERSION NPU驱动版本
      - NPU_CORE_USAGE NPU 利用率
      - NPU_PROC NPU 进程状态
      - NPU_HEALTH NPU 芯片健康状态
      - NPU_COMPATIBILITY NPU 驱动和硬件兼容性
      - ASCEND_DMI_CANNCANN与驱动兼容性诊断
      - ASCEND_DMI_DRIVER 驱动健康诊断
      - ASCEND_DMI_NETWORK 网络健康诊断
      - ASCEND_DMI_HBM HBM诊断
      - ASCEND_DMI_SIGNAL_QUALITY 信号质量诊断
      - UDP_PORT 源端口配置值诊断
      - DEEP_BAND_WIDTH BAND WIDTH
      - DEEP_AI_FLOPS Aiflops
      - DEEP_EYE_DIAGRAM 眼图测试
      - DEEP_AI_CORE AI Core压测
      - DEEP_HBM HBM压测
      - DEEP_P2P P2P压测
      - DEEP_SINGLE_HCCL 单机HCCL通信带宽测试
      - DEEP_MULTI_HCCL 多机HCCL参数面通信带宽测试
      - NPU_MODEL NPU卡类型
      - NPU_FIRMWARE NPU固件驱动版本
      - NPU_MCU NPU MCU版本
      - NPU_VRD NPU VRD固件版本
      - ROCE_TEST RoCE网络带宽测试
      - HYPER_PLANE 多机HCCL超平面通信带宽测试
      - CONTAINER_TYPE_VERSION Container类型和版本
      - DATA_DISK_PARTITION_TYPE 数据盘分区类型
      - LOCAL_DISK_USAGE 本地磁盘利用率
      - NPU_PROC_RESIDUAL NPU残留进程
      - MAIN_NETWORK_CARD_MTU 主网卡MTU值
      - ROCE_NETWORK_CARD_MTU ROCE网卡MTU值
      - NPU_RESERVED_PORT NPU预留端口
      - ENABLE_PFC_PRIORITY_QUEUE 使能PFC优先队列配置
      - PFC_WATERLINE PFC水线
      - SFS_CLIENT_OS_BUFFER_SIZE SFS客户端缓存大小
      - NPU_PCIE NPU pcie建链信息
      - NPU_LINK NPU参数面网卡link状态
      - NPU_NET_HEALTH NPU网络健康
      - NPU_LINK_STAT NPU光模块闪断
      - NPU_WARN NPU warning告警
      - NPU_VRAM_RESIDUAL NPU显存残留
      - NPU_TLS TLS开关
      - NPU_HCCS_HEALTH NPU hccs健康状态
      - NPU_OPTICAL NPU收发光功率
      - NPU_MEDIA_SNR NPU光模块Media SNR
      - NPU_HOST_SNR NPU光模块Host SNR
      - NPU_SERDES NPU serdes
      - PORT_DOWNGRADE 端口降 Lane
      - HBM_DOUBLE_BIT_ERROR 多比特 ECC
      - NPU_CDR_SNR cdrSNR
    **默认取值**：不涉及。
  --item_configs.[N].times
    optional    integer    body    **参数解释**：执行轮次。
    **约束限制**：不涉及。
    **取值范围**：[0,100]。
    **默认取值**：不涉及。
  --modelarts_offering_type
    optional    string    body    **参数解释**：ModelArts产品形态。
    **约束限制**：不涉及。
    **取值范围**：
      - STANDARD：ModelArts Standard
      - LITE-CLUSTER：ModelArts Lite-Cluster
      - LITE-DEVSERVER：ModelArts Lite-Server（过时，由LITE-SERVER代替）
      - LITE-SERVER：ModelArts Lite-Server
    **默认取值**：不涉及。
  --node_ids.[N]
    optional    array<string>    body    **参数解释**：节点id。
    **约束限制**：不涉及。
    **取值范围**：长度为[1,64]的英文字符、数字、下划线(_)和中划线(-)的组合。
    **默认取值**：不涉及。
  --nodes.[N]
    optional    array<string>    body    **参数解释**：巡检对象，节点名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --pool_name
    optional    string    body    **参数解释**：巡检对象，AI专属资源池/弹性集群名称。
    **约束限制**：不涉及。
    **取值范围**：长度为[4,255]的英文字符、数字、下划线(_)和中划线(-)的组合。
    **默认取值**：不涉及。
  --server_ids.[N]
    optional    array<string>    body    **参数解释**：节点id。
    **约束限制**：不涉及。
    **取值范围**：长度为[1,64]的英文字符、数字、下划线(_)和中划线(-)的组合。
    **默认取值**：不涉及。
  --workspace_id
    optional    string    body    **参数解释**：工作空间ID。
    **约束限制**：不涉及。
    **取值范围**：0或长度为32的字符串。
    **默认取值**：0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateInspectionJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateInspectionJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "description of job",
    "diagnosis_object": "TENANT_POOL",
    "exclude_node_ids": [
      {}
    ],
    "exclude_nodes": [
      {}
    ],
    "item_configs": [
      {
        "external_param": {
          "group_size": 2,
          "is_divide": true,
          "stress_count": 10,
          "stress_time": 3600
        },
        "interval_time": 1000,
        "item_type": "DEEP_AI_CORE",
        "times": 1
      }
    ],
    "modelarts_offering_type": "STANDARD",
    "name": "InspectionJob-1",
    "node_ids": [
      {}
    ],
    "nodes": [
      {}
    ],
    "pool_name": "pool-1",
    "server_ids": [
      {}
    ],
    "types": [
      {}
    ],
    "workspace_id": "0"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateInspectionJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  creator
    string    **参数解释**：创建者。
    **取值范围**：[0,50]。
  description
    string    **参数解释**：添加的对作业的描述。
    **约束限制**：不涉及。
    **取值范围**：字符串,长度为0到256之间。
    **默认取值**：
  id
    string    **参数解释**：巡检作业ID。
    **取值范围**：长度为[1,36]的英文字符、数字和中划线(-)的组合。
  item_configs.[N]
    array<object>    **参数解释**：巡检压测用例信息。
    **取值范围**：不涉及。
  name
    string    **参数解释**：作业名称。
    **取值范围**：长度为[1,64]的数字、中文、英文、下划线（_）或中划线（-）组成的字符。
  status
    string    **参数解释**：作业状态。
    **取值范围**：
      - CREATING：创建中
      - CREATE_FAILED: 创建失败
      - PENDING：排队中
      - RUNNING：运行中
      - FAILED：作业失败
      - SUCCEEDED：作业成功
      - TIMEOUT：作业超时
      - TERMINATING：终止中
      - TERMINATED：作业终止
  types.[N]
    array<string>    **参数解释**：巡检类型。
    **取值范围**：
      - STANDARD：标准巡检
      - DEEP：深度巡检
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "creator": "creator-1",
  "description": "description of job",
  "id": "f8ab3ae2-2111-4be9-a5a9-ddf84cadfd3e",
  "item_configs": [
    {
      "external_param": {
        "group_size": 2,
        "is_divide": true,
        "stress_count": 10,
        "stress_time": 3600
      },
      "inspection_type": "STANDARD",
      "interval_time": 1000,
      "item_category": "HOST_CONFIG_STATUS",
      "item_type": "DEEP_AI_CORE",
      "times": 1
    }
  ],
  "name": "InspectionJob-1",
  "status": "CREATING",
  "types": [
    "STANDARD"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "param error",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "Incorrect token or token resolution failed",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "X-Auth-Token is invalid in the request",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "internal error",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
