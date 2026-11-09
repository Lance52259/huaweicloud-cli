# AddEcnWithIeg

绑定智能企业网关到企业连接网络

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/enterprise-connect/enterprise-connect-network/{{ecn_id}}/relationship/intelligent-enterprise-gateway`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户账号ID
  --ecn_id
    required    string    path    企业连接网络ID
  --ieg_id
    required    string    body    智能企业网关ID
  --region_id
    required    string    body    区域ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EC AddEcnWithIeg --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC AddEcnWithIeg --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ieg_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "region_id": "cn-north-4"
  },
  "path": {
    "domain_id": "value",
    "ecn_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EC AddEcnWithIeg --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    企业连接网络绑定智能企业网关ID
  ieg_id
    string    智能企业网关ID
  region_id
    string    区域ID
  status
    string    状态
  health_status
    string    健康状态
  created_at
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_at": "2021-12-22T09:12:33.001Z",
  "health_status": "normal",
  "id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "ieg_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "region_id": "cn-north-4",
  "status": "binding"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
