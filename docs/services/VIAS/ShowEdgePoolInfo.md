# ShowEdgePoolInfo

查询边缘资源池详情

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-pools/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    边缘资源池id，满足正则^[a-zA-Z0-9-]{1,64}$
```

## 请求示例

```bash
hcloud VIAS ShowEdgePoolInfo --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    边缘池ID
  name
    string    边缘池名称
  description
    string    描述信息
  state
    string    边缘池状态
  project_id
    string    用户项目ID
  workspace_id
    string    工作空间ID
  created_at
    integer    创建时间
  updated_at
    integer    更新时间
  nodes.[N].id
    string    边缘节点ID。
  nodes.[N].name
    string    边缘池名称。
  nodes.[N].description
    string    描述信息。描述为空则不返回该字段。
  nodes.[N].state
    string    边缘池状态
  nodes.[N].cpu
    integer    CPU核心数量。
  nodes.[N].arch
    string    计算机架构。
  nodes.[N].enable_gpu
    boolean    是否使用GPU。
  nodes.[N].enable_npu
    boolean    是否使用NPU。
  nodes.[N].memory
    integer    内存大小。
  nodes.[N].gpu_info.[N].name
    string    GPU卡名称
  nodes.[N].gpu_info.[N].driver_version
    string    GPU卡驱动版本
  nodes.[N].gpu_info.[N].type
    string    GPU卡类型
  nodes.[N].gpu_info.[N].capacity
    string    GPU卡容量
  nodes.[N].npu_info.[N].name
    string    NPU卡名称
  nodes.[N].npu_info.[N].driver_version
    string    NPU卡驱动版本
  nodes.[N].npu_info.[N].type
    string    NPU卡类型
  nodes.[N].npu_info.[N].capacity
    string    NPU卡容量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": 1683344661036,
  "id": "xxx",
  "name": "yundao2",
  "nodes": [
    {
      "arch": "x86_64",
      "cpu": 16,
      "enable_gpu": true,
      "enable_npu": false,
      "gpu_info": [
        {
          "capacity": "15079Mi",
          "driver_version": "418.67",
          "name": "gp0",
          "type": "Tnt004"
        }
      ],
      "id": "xxx",
      "memory": 64263,
      "name": "测试边缘节点-2",
      "npu_info": [],
      "state": "Running"
    }
  ],
  "project_id": "xxx",
  "state": "Running",
  "updated_at": 1683344661036,
  "workspace_id": "0"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "advice": "Ensure that the entered parameter is valid.",
  "detail": "string",
  "error_code": "VIAS.00010001",
  "error_msg": "Invalid parameter: user_id.",
  "params": [
    "string"
  ],
  "reason": "Invalid parameter."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "advice": "Ensure that the entered parameter is valid.",
  "detail": "string",
  "error_code": "VIAS.00010001",
  "error_msg": "Invalid parameter: user_id.",
  "params": [
    "string"
  ],
  "reason": "Invalid parameter."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
