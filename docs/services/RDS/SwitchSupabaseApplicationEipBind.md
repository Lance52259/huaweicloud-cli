# SwitchSupabaseApplicationEipBind

异步绑定/解绑EIP。is_bind=true时public_ip_id和public_ip_address必填。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/ai-application/{{application_id}}/supabase/public-eip`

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
  --is_bind
    required    boolean    body    true绑定，false解绑。is_bind=true时public_ip_id和public_ip_address必填。
  --public_ip_address
    optional    string    body    弹性公网IP地址。
  --public_ip_id
    optional    string    body    弹性公网IP ID（UUID）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS SwitchSupabaseApplicationEipBind --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS SwitchSupabaseApplicationEipBind --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "is_bind": true,
    "public_ip_address": "value",
    "public_ip_id": "value"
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
hcloud RDS SwitchSupabaseApplicationEipBind --cli-profile=profileName --cli-jsonInput=request.json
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
