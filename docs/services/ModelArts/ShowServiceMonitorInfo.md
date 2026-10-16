# ShowServiceMonitorInfo

查询服务监控信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/services/{{service_id}}/monitor`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    required    string    path    服务ID。
  --node_id
    optional    string    query    待查询的边缘节点ID，仅当infer_type为edge时可指定，默认查询所有节点。
```

## 请求示例

```bash
hcloud ModelArts ShowServiceMonitorInfo --cli-profile=profileName --project_id=value --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_name
    string    服务名称。
  service_id
    string    服务ID。
  monitors.[N].failed_times
    integer    模型实例调用失败次数，在线服务字段。
  monitors.[N].model_version
    string    模型版本，在线服务字段。
  monitors.[N].cpu_memory_total
    integer    总内存，单位MB。
  monitors.[N].gpu_usage
    number    已使用GPU个数。
  monitors.[N].node_name
    string    节点名称，边缘服务字段。
  monitors.[N].gpu_total
    number    总GPU个数。
  monitors.[N].model_id
    string    模型ID，在线服务字段。
  monitors.[N].invocation_times
    integer    模型实例的总调用次数，在线服务字段。
  monitors.[N].cpu_core_usage
    number    已使用CPU核数。
  monitors.[N].cpu_core_total
    number    总CPU核数。
  monitors.[N].model_name
    string    模型名称，在线服务字段。
  monitors.[N].cpu_memory_usage
    integer    已使用内存，单位MB。
  monitors.[N].node_id
    string    边缘节点ID，边缘服务字段。
  monitors.[N].model_running_instance_count
    integer    模型运行中实例数。
  monitors.[N].model_instance_count
    integer    模型实例数。
  monitors.[N].gpu_memory_total
    number    gpu总显存，单位MB。
  monitors.[N].gpu_memory_usage
    number    已使用gpu显存，单位MB。
  monitors.[N].npu_total
    number    总NPU个数。
  monitors.[N].npu_usage
    number    已使用NPU个数。
  monitors.[N].npu_memory_total
    number    npu总显存，单位MB。
  monitors.[N].npu_memory_usage
    number    已使用npu显存，单位MB。
  service_running_instance_count
    integer    服务运行中实例数量。
  service_instance_count
    integer    服务实例数量。
  req_count_per_min
    integer    服务分钟调用量，这里指当前时间上一分钟的服务调用总量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "monitors": [
    {
      "cpu_core_total": 4,
      "cpu_core_usage": 2.4,
      "cpu_memory_total": 8192,
      "cpu_memory_usage": 2011,
      "failed_times": 1,
      "gpu_total": 1,
      "gpu_usage": 0.6,
      "invocation_times": 50,
      "model_id": "0e07b41b-173e-42db-8c16-8e1b44cc0d44",
      "model_name": "minst",
      "model_version": "1.0.0"
    }
  ],
  "service_id": "195c1f2d-136d-40af-a0f3-db5717d2634a",
  "service_name": "mnist"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
