# AddProtectedInstanceNic

给指定的保护实例添加网卡。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/protected-instances/{{protected_instance_id}}/nic`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud SDRS AddProtectedInstanceNic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS AddProtectedInstanceNic --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ip_address": "string",
    "security_groups": [
      {
        "id": "string"
      }
    ],
    "subnet_id": "string"
  },
  "path": {
    "project_id": "value",
    "protected_instance_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SDRS AddProtectedInstanceNic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
