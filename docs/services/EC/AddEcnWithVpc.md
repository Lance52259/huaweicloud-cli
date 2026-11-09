# AddEcnWithVpc

关联虚拟私有云到企业连接网络

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/enterprise-connect/enterprise-connect-network/{{ecn_id}}/relationship/vpc`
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
  --local_subnet_list.[N]
    required    array<string>    body    本端子网列表
  --region_id
    required    string    body    区域ID
  --region_project_id
    required    string    body    虚拟私有云区域项目ID
  --subnet_id
    required    string    body    子网ID
  --vpc_id
    required    string    body    虚拟私有云ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EC AddEcnWithVpc --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC AddEcnWithVpc --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "local_subnet_list": [
      {}
    ],
    "region_id": "string",
    "region_project_id": "string",
    "subnet_id": "string",
    "vpc_id": "string"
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
hcloud EC AddEcnWithVpc --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    企业连接网络关联虚拟私有云ID
  vpc_id
    string    虚拟私有云ID
  subnet_id
    string    子网ID
  local_subnet_list.[N]
    array<string>    本端子网列表
  remote_subnet_list.[N]
    array<string>    对端子网列表
  region_id
    string    区域ID
  status
    string    状态
  created_at
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_at": "2021-12-22T09:12:33.001Z",
  "id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "local_subnet_list": [
    "string"
  ],
  "region_id": "cn-north-4",
  "remote_subnet_list": [
    "string"
  ],
  "status": "binding",
  "subnet_id": "8942a41f-97b9-4666-a960-7bda41d08580",
  "vpc_id": "cb4a631d-2e3f-4e33-88f6-ca3fa348c36c"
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
