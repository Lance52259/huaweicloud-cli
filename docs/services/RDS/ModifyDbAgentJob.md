# ModifyDbAgentJob

修改数据库代理作业。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/db-jobs/{{job_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --instance_id
    required    string    path    实例ID
  --job_id
    required    string    path    作业ID
  --profile_id
    required    string    body    配置文件id。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ModifyDbAgentJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ModifyDbAgentJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "profile_id": "value"
  },
  "path": {
    "instance_id": "value",
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ModifyDbAgentJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent_type": "snapshot",
  "is_enabled": true,
  "is_exist_failure": true,
  "job_id": "BC809208-4C1E-44DC-AF98-48E71B374440",
  "job_name": "Distribution clean up: distribution",
  "profile_id": "1",
  "profile_name": "Default agent profile",
  "run_status": "1"
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
