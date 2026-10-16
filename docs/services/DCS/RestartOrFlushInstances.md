# RestartOrFlushInstances

重启运行中的DCS缓存实例。

清空Redis4.0/Redis5.0的实例数据，数据清空后，无法撤销，且无法恢复，请谨慎操作。


- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    optional    string    body    对实例的操作：
    
    restart: 强制重启
    
    soft_restart: 软重启，只重启进程
    
    flush: 清空数据
    > 当前版本，只有Redis 4.0和Redis 5.0实例支持清空数据功能，即flush操作。
  --instances.[N]
    optional    array<string>    body    实例的ID列表。
```

## 请求示例

1. 执行 `hcloud DCS RestartOrFlushInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS RestartOrFlushInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "instances": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DCS RestartOrFlushInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].result
    string    操作结果，取值有success或failed。
  results.[N].instance
    string    缓存实例ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "instance": "e3a7019c-8824-4c1a-8289-5300f19b9f64",
      "result": "success"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
