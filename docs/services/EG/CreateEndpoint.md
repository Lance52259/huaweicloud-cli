# CreateEndpoint

创建访问端点。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/endpoints`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    endpoint名称，租户下唯一，由字母、数字、点、下划线和中划线组成，必须以字母或数字开头
  --subnet_id
    required    string    body    访问端点所在的子网的ID
  --vpc_id
    required    string    body    访问端点所在的VPC的ID
  --description
    optional    string    body    描述
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EG CreateEndpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG CreateEndpoint --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "name": "endpoint",
    "subnet_id": "84758cf5-9c62-43ae-a778-3dbd8370c0a4",
    "vpc_id": "68bfbcc1-dff2-47e4-a9d4-332b9bc1b8de"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EG CreateEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    访问端点ID
  name
    string    用户指定的访问端点名称
  vpc_id
    string    访问端点所在的VPC的ID
  subnet_id
    string    访问端点所在的子网的ID
  domain
    string    访问域名
  description
    string    描述
  status
    string    访问端点状态
  error_info.error_code
    string    错误码
  error_info.error_detail
    string    错误详情
  error_info.error_msg
    string    错误信息
  type
    string    访问端点类型
  scalable
    boolean    是否可更新
  created_time
    string    创建UTC时间
  updated_time
    string    更新UTC时间
  endpoints.[N].endpoint_service_id
    string    访问端点的服务ID
  endpoints.[N].endpoint_service_name
    string    访问端点的服务名称
  endpoints.[N].marker_id
    string    访问端点的终端节点的报文ID
  endpoints.[N].id
    string    访问端点的终端节点ID
  endpoints.[N].ip
    string    访问端点的终端节点IP
  endpoints.[N].created_time
    string    访问端点的终端节点创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
