# UpdateEndpointRoutetable

修改终端节点的路由表。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/vpc-endpoints/{{vpc_endpoint_id}}/routetables`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpc_endpoint_id
    required    string    path    终端节点的ID。
  --routetables.[N]
    required    array<string>    body    路由表ID列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPCEP UpdateEndpointRoutetable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPCEP UpdateEndpointRoutetable --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "routetables": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "vpc_endpoint_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPCEP UpdateEndpointRoutetable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  routetables.[N]
    array<string>    路由表ID列表。
    若未指定，返回默认VPC下路由表ID。
    更新Gateway类型终端节点服务的终端节点时，显示此参数。
  error.[N].bind_failed.[N].id
    string    路由表ID。
  error.[N].bind_failed.[N].error_message
    string    详细错误信息。
  error.[N].unbind_failed.[N].id
    string    路由表ID。
  error.[N].unbind_failed.[N].error_message
    string    详细错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "routetables": [
    "705290f3-0d00-41f2-aedc-71f09844e879"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
