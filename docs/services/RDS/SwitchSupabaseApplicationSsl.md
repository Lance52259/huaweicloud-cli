# SwitchSupabaseApplicationSsl

异步开关SSL。enable_ssl=false时cert_id必须为空；enable_ssl=true时cert_id必填。
SSL切换后需手动同步Auth相关URL协议（http<->https），否则认证可能故障。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/ai-application/{{application_id}}/supabase/switch-ssl`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    -
  --application_id
    required    string    path    -
  --enable_ssl
    required    boolean    body    是否开启SSL。false时cert_id必须为空；true时cert_id必填。
  --cert_id
    optional    string    body    证书ID。enable_ssl=true时必填。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS SwitchSupabaseApplicationSsl --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS SwitchSupabaseApplicationSsl --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cert_id": "value",
    "enable_ssl": true
  },
  "path": {
    "application_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS SwitchSupabaseApplicationSsl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
