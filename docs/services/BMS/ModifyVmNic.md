# ModifyVmNic

编辑port

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/baremetalservers/nics/{{nic_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --nic_id
    required    string    path    -
  --nic.device_owner
    optional    string    body    -
  --nic.ip_addresses.[N]
    optional    array<string>    body    -
  --nic.reverse_binding.[N]
    optional    array<boolean>    body    -
  --nic.subnet_id
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud BMS ModifyVmNic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BMS ModifyVmNic --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "nic": {
      "device_owner": "value",
      "ip_addresses": [
        {}
      ],
      "reverse_binding": [
        {}
      ],
      "subnet_id": "value"
    }
  },
  "path": {
    "nic_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud BMS ModifyVmNic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  port_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "port_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
