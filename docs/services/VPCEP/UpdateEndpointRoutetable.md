# UpdateEndpointRoutetable

修改终端节点的路由表。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/vpc-endpoints/{{vpc_endpoint_id}}/routetables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpc_endpoint_id
    required    string    path    终端节点的ID。
  --routetables.[N]
    required    array<string>    body    路由表ID列表。
```

## 请求示例

1. 执行 `hcloud VPCEP UpdateEndpointRoutetable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPCEP UpdateEndpointRoutetable --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud VPCEP UpdateEndpointRoutetable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
