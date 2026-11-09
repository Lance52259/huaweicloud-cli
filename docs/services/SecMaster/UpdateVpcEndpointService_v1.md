# UpdateVpcEndpointService

更新VPC终端节点服务

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/nodes/vpc-endpoint-services`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --subnet_id
    optional    string    query    子网ID
  --vpc_id
    optional    string    query    虚拟私有云ID
  --list.[N].subnet_id
    optional    string    body    子网ID
  --list.[N].type
    optional    string    body    **参数解释**:
    Vpc服务状态
    - MANAGE 管理通道
    - DATA 数据通道
    
    **约束限制**
    不涉及 
    **取值范围**:
    - MANAGE
    - DATA
    
    **默认值**
    不涉及
  --list.[N].vpc_endpoint_address
    optional    string    body    Vpc 端点地址
  --list.[N].vpc_endpoint_id
    optional    string    body    Vpc 端点ID
  --list.[N].vpc_endpoint_service_id
    optional    string    body    Vpc端点服务ID
  --list.[N].vpc_id
    optional    string    body    UUID
  --subnet_id
    optional    string    body    子网ID
  --vpc_id
    optional    string    body    UUID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateVpcEndpointService/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateVpcEndpointService/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "list": [
      {
        "subnet_id": "string",
        "type": "MANAGE",
        "vpc_endpoint_address": "string",
        "vpc_endpoint_id": "string",
        "vpc_endpoint_service_id": "string",
        "vpc_id": "00000000-0000-0000-0000-000000000000"
      }
    ],
    "subnet_id": "string",
    "vpc_id": "00000000-0000-0000-0000-000000000000"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "subnet_id": "value",
    "vpc_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateVpcEndpointService/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    创建成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
