# BatchFreezeDevices

设备批量下线

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/link/instances/{{instance_id}}/devices/force-offline`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --device_ids.[N]
    required    array<integer>    body    设备ID
```

## 请求示例

1. 执行 `hcloud ROMA BatchFreezeDevices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA BatchFreezeDevices --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "device_ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA BatchFreezeDevices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success.[N].id
    integer    设备ID
  success.[N].device_name
    string    设备名称
  success.[N].device_id
    integer    设备ID（兼容20.0）
  failed.[N].id
    integer    设备ID
  failed.[N].device_name
    string    设备名称
  failed.[N].device_id
    integer    设备ID（兼容20.0）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failed": {
    "device_id": 711553,
    "device_name": "failed",
    "id": 711553
  },
  "success": {
    "device_id": 711554,
    "device_name": "success",
    "id": 711554
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
