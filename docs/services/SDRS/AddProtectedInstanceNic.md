# AddProtectedInstanceNic

给指定的保护实例添加网卡。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/protected-instances/{{protected_instance_id}}/nic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --protected_instance_id
    required    string    path    保护实例的ID。
  --subnet_id
    required    string    body    添加网卡的子网ID。该参数是子网的network_id，和neutron_network_id的值保持一致。
  --ip_address
    optional    string    body    IP地址，若无该参数表示自动分配IP地址。
  --security_groups.[N].id
    optional    string    body    安全组的ID。
```

## 请求示例

1. 执行 `hcloud SDRS AddProtectedInstanceNic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS AddProtectedInstanceNic --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ip_address": "value",
    "security_groups": [
      {
        "id": "value"
      }
    ],
    "subnet_id": "value"
  },
  "path": {
    "project_id": "value",
    "protected_instance_id": "value"
  }
}
```

```bash
hcloud SDRS AddProtectedInstanceNic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    成功返回jobId信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "0000000062db92d70162db9d200f32dh"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
