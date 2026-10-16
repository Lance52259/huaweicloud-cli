# ListStatisticsOfRunningInstances

查询当前租户下处于“运行中”状态的缓存实例的统计信息。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/statistic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DCS ListStatisticsOfRunningInstances --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  statistics.[N].input_kbps
    string    缓存实例网络入流量，单位：Kbps。
  statistics.[N].output_kbps
    string    缓存实例网络出流量，单位：Kbps。
  statistics.[N].instance_id
    string    实例ID。
  statistics.[N].keys
    integer    缓存存储的数据条数。
  statistics.[N].used_memory
    integer    缓存已经使用内存，单位：MB。
  statistics.[N].max_memory
    integer    缓存的总内存，单位：MB。
  statistics.[N].cmd_get_count
    integer    缓存get命令被调用次数。
  statistics.[N].cmd_set_count
    integer    缓存set命令被调用次数。
  statistics.[N].used_cpu
    string    CPU使用率，单位：百分比。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "statistics": [
    {
      "cmd_get_count": 0,
      "cmd_set_count": 0,
      "input_kbps": "0.0",
      "instance_id": "e008652d-18e0-43ff-924e-072261e0372a",
      "keys": 0,
      "max_memory": 460,
      "output_kbps": "0.0",
      "used_cpu": "0.0",
      "used_memory": 0
    },
    {
      "cmd_get_count": 0,
      "cmd_set_count": 0,
      "input_kbps": "0.0",
      "instance_id": "c577a1eb-33b7-42c7-8231-ad32358599ac",
      "keys": 0,
      "max_memory": 460,
      "output_kbps": "0.0",
      "used_cpu": "0.0",
      "used_memory": 0
    },
    {
      "cmd_get_count": 0,
      "cmd_set_count": 0,
      "input_kbps": "0.03",
      "instance_id": "e8b98471-55d5-4695-b0bb-8f336a98e207",
      "keys": 0,
      "max_memory": 460,
      "output_kbps": "1.19",
      "used_cpu": "0.0",
      "used_memory": 0
    },
    {
      "cmd_get_count": 0,
      "cmd_set_count": 0,
      "input_kbps": "0.0",
      "instance_id": "bc61c690-4b34-4cbe-9ce3-11246aea7aba",
      "keys": 0,
      "max_memory": 6963,
      "output_kbps": "0.0",
      "used_cpu": "0.0",
      "used_memory": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
