# GetInstancesOpsResourceUsage

查询资源利用率

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/ops/resource-usage`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --instance_id
    required    string    path    实例ID
  --resource_type
    optional    string    query    资源类型。取值范围：cpu、mem、disk、disk_week、io。
```

## 请求示例

```bash
hcloud RDS GetInstancesOpsResourceUsage --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cpu
    string    CPU利用率信息。
  cpu.contrast
    number    对比值。
  cpu.total
    number    总量。
  cpu.unit
    string    单位。
  cpu.value
    number    当前使用量。
  disk
    string    磁盘利用率信息。
  disk.contrast
    number    对比值。
  disk.total
    number    总量。
  disk.unit
    string    单位。
  disk.value
    number    当前使用量。
  io
    string    IO利用率信息。
  io.contrast
    number    对比值。
  io.total
    number    总量。
  io.unit
    string    单位。
  io.value
    number    当前使用量。
  mem
    string    内存利用率信息。
  mem.contrast
    number    对比值。
  mem.total
    number    总量。
  mem.unit
    string    单位。
  mem.value
    number    当前使用量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cpu": {
    "contrast": 0.54,
    "total": 2,
    "unit": "core",
    "value": 1.01
  },
  "disk": {
    "contrast": 0.54,
    "total": 2,
    "unit": "core",
    "value": 1.01
  },
  "io": {
    "contrast": 0.54,
    "total": 2,
    "unit": "core",
    "value": 1.01
  },
  "mem": {
    "contrast": 0.54,
    "total": 2,
    "unit": "core",
    "value": 1.01
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
