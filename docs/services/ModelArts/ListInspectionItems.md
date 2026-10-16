# ListInspectionItems

查询巡检项列表用于获取系统中已定义的巡检检查项信息，适用于查看特定任务的检查内容、创建或修改任务时选择检查项，以及根据设备类型或区域筛选巡检项等场景。使用该功能前需确保用户具有查询权限，且系统中存在巡检项数据。查询成功后，系统返回巡检项的详细列表，并记录操作日志。若出现权限不足、参数错误或资源不存在等情况，系统将返回相应错误提示。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/brain/inspection-jobs/{{job_id}}/items`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    **参数解释**：作业ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32的英文字符、数字的组合。
    **默认取值**：不涉及。
  --inspection_type
    required    string    query    **参数解释**：巡检类型。
    **约束限制**：不涉及。
    **取值范围**：
      - STANDARD：标准巡检
      - DEEP：深度巡检
    **默认取值**：不涉及。
  --execute_status
    optional    string    query    **参数解释**：巡检项执行状态。
    **约束限制**：不涉及。
    **取值范围**：
      - WAITING：排队中
      - RUNNING：执行中
      - ABNORMAL：异常
      - NORMAL：正常
    **默认取值**：不涉及。
  --item_categories
    optional    string    query    **参数解释**：巡检类目。
    **约束限制**：不涉及。
    **取值范围**：
      - HOST_CONFIG_STATUS：主机配置和状态
      - NPU_HEALTH_CHECK：NPU健康检查
      - NPU_PERFORMANCE：NPU性能诊断
      - NPU_STRESS_TEST：NPU压测
      - NETWORK_STRESS_TEST：网络压测
    **默认取值**：不涉及。
  --item_category
    optional    string    query    **参数解释**：巡检类目。
    **约束限制**：不涉及。
    **取值范围**：
      - HOST_CONFIG_STATUS：主机配置和状态
      - NPU_HEALTH_CHECK：NPU健康检查
      - NETWORK_STATUS：网络状态
      - NPU_PERFORMANCE：NPU性能诊断
      - NPU_STRESS_TEST：NPU压测
      - NETWORK_STRESS_TEST：网络压测
      - HOST_STRESS_TEST：主机压测
    **默认取值**：不涉及。
  --item_type
    optional    string    query    **参数解释**：巡检检查项类型，不指定检查项时返回所有类型。
    **约束限制**：不涉及。
    **取值范围**：
      - OS_CPU_USAGE 主机CPU利用率
      - OS_MEMORY_USED 主机DDR利用率
      - OS_IOSTAT_USED 主机IOStat利用率
      - OS_PROCESS_INFO 主机进程状态
      - OS_DISK_USAGE 磁盘空间使用率
      - OS_VERSION 主机OS版本
      - OS_HUGE_PAGE 主机透明大页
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
  --item_types
    optional    string    query    **参数解释**：巡检检查项类型，不指定检查项时返回所有类型。
    **约束限制**：不涉及。
    **取值范围**：
      - OS_CPU_USAGE 主机CPU利用率
      - OS_MEMORY_USED 主机DDR利用率
      - OS_IOSTAT_USED 主机IOStat利用率
      - OS_PROCESS_INFO 主机进程状态
      - OS_DISK_USAGE 磁盘空间使用率
      - OS_VERSION 主机OS版本
      - OS_HUGE_PAGE 主机透明大页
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
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：[1,100]。
    **默认取值**：10。
  --offset
    optional    integer    query    **参数解释**：偏移量，表示从此偏移量开始查询。
    **约束限制**：不涉及。
    **取值范围**：[0,1000000000]。
    **默认取值**：0。
  --result_status
    optional    string    query    **参数解释**：结果。
    **约束限制**：不涉及。
    **取值范围**：
      - ABNORMAL：异常
      - NORMAL：正常
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ListInspectionItems --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListInspectionItems --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "execute_status": "value",
    "inspection_type": "value",
    "item_categories": "value",
    "item_category": "value",
    "item_type": "value",
    "item_types": "value",
    "limit": 1,
    "offset": 1,
    "result_status": "value"
  }
}
```

```bash
hcloud ModelArts ListInspectionItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].abnormal_node_count
    integer    **参数解释**：异常节点数量。
    **取值范围**：[0,1000]。
  items.[N].execute_status
    string    **参数解释**：巡检项执行状态。
    **取值范围**：
      - WAITING：排队中
      - RUNNING：执行中
      - ABNORMAL：异常
      - NORMAL：正常
  items.[N].item_category
    string    **参数解释**：巡检类目。
    **取值范围**：
      - HOST_CONFIG_STATUS：主机配置和状态
      - NPU_HEALTH_CHECK：NPU健康检查
      - NPU_PERFORMANCE：NPU性能诊断
      - NPU_STRESS_TEST：NPU压测
      - NETWORK_STRESS_TEST：网络压测
  items.[N].item_category_name
    string    **参数解释**：巡检类目名称。
    **取值范围**：[0,50]。
  items.[N].item_type
    string    **参数解释**：巡检检查项类型。
    **取值范围**：
      - OS_CPU_USAGE 主机CPU利用率
      - OS_MEMORY_USED 主机DDR利用率
      - OS_IOSTAT_USED 主机IOStat利用率
      - OS_PROCESS_INFO 主机进程状态
      - OS_DISK_USAGE 磁盘空间使用率
      - OS_VERSION 主机OS版本
      - OS_HUGE_PAGE 主机透明大页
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
  items.[N].item_type_name
    string    **参数解释**：巡检项名称。
    **取值范围**：[0,50]。
  items.[N].node_count
    integer    **参数解释**：节点数量。
    **取值范围**：[0,1000]。
  items.[N].result_status
    string    **参数解释**：巡检结果。
    **取值范围**：
      - ABNORMAL：异常
      - NORMAL：正常
  items.[N].status_message
    string    **参数解释**：状态信息，如执行失败的失败信息。
    **取值范围**：[0,500]。
  items.[N].suggestion
    string    **参数解释**：处理建议。
    **取值范围**：[0,500]。
  items.[N].detail
    string    **参数解释**：巡检详情。
    **取值范围**：[0,5000]。
  total
    integer    **参数解释**：巡检项总数。
    **取值范围**：[0,1000]。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "abnormal_node_count": 0,
      "detail": "string",
      "execute_status": "NORMAL",
      "item_category": "HOST_CONFIG_STATUS",
      "item_category_name": "主机配置和状态",
      "item_type": "DEEP_AI_CORE",
      "item_type_name": "CPU使用率",
      "node_count": 0,
      "result_status": "NORMAL",
      "status_message": "失败原因",
      "suggestion": ""
    }
  ],
  "total": 0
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "resource not found",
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
