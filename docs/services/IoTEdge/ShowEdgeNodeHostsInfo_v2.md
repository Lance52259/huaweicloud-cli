# ShowEdgeNodeHostsInfo

查询边缘节点下的主机详情

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    边缘节点ID
```

## 请求示例

```bash
hcloud IoTEdge ShowEdgeNodeHostsInfo/v2 --cli-profile=profileName --project_id=value --edge_node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  hosts.[N].host_tag
    string    主机标签DEFAULT|MASTER|SLAVE
  hosts.[N].host_status
    string    主机工作状态(ONLINE|OFFLINE)
  hosts.[N].os_name
    string    边缘节点操作系统。例如：Ubuntu 20.04；CentOS 7.9。不同于os_type边缘节点系统类型。
  hosts.[N].host_name
    string    边缘节点主机名
  hosts.[N].container_version
    string    容器运行时版本
  hosts.[N].nics.[N].eth
    string    网卡信息，如eth0,eth1
  hosts.[N].nics.[N].ip
    string    网卡ip
  hosts.[N].nics.[N].mask_len
    integer    子网掩码的位数
  hosts.[N].specification
    string    网络规格，如4 cores | 3867 MB
  hosts.[N].npu_details.[N].device_id
    string    昇腾设备ID
  hosts.[N].npu_details.[N].npu_type
    string    AI加速卡型号，如D310推理卡、D310P推理卡、D910训练卡。
  hosts.[N].npu_details.[N].product_name
    string    昇腾设备产品类型
  hosts.[N].npu_details.[N].ai_core
    integer    AI加速卡包含ai核个数
  hosts.[N].npu_details.[N].health
    string    昇腾设备健康状态
  hosts.[N].npu_details.[N].error_msg
    string    昇腾设备故障信息
  hosts.[N].npu_details.[N].used_info.[N].module_id
    string    模块名称
  hosts.[N].npu_details.[N].used_info.[N].used_ai_core_num
    integer    模块使用AI核的个数
  hosts.[N].npu_details.[N].used_info.[N].used_cpu_core_num
    integer    模块使用NPU芯片中的cpu核数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "hosts": [
    {
      "container_version": "17.0.1",
      "host_name": "string",
      "host_status": "ONLINE",
      "host_tag": "string",
      "nics": [
        {
          "eth": "string",
          "ip": "string",
          "mask_len": 24
        }
      ],
      "npu_details": [
        {
          "ai_core": 2,
          "device_id": "davinci0",
          "error_msg": "string",
          "health": "healthy",
          "npu_type": "string",
          "product_name": "Atlas 300I Model 3010",
          "used_info": [
            {
              "module_id": "user_npu_module",
              "used_ai_core_num": 2,
              "used_cpu_core_num": 2
            }
          ]
        }
      ],
      "os_name": "Euler 2.0",
      "specification": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
