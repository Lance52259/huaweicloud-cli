# UpdateVpcEndpointService

更新VPC终端节点服务

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/nodes/vpc-endpoint-services`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud SecMaster UpdateVpcEndpointService/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateVpcEndpointService/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "list": [
      {
        "subnet_id": "value",
        "type": "value",
        "vpc_endpoint_address": "value",
        "vpc_endpoint_id": "value",
        "vpc_endpoint_service_id": "value",
        "vpc_id": "value"
      }
    ],
    "subnet_id": "value",
    "vpc_id": "value"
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

```bash
hcloud SecMaster UpdateVpcEndpointService/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
