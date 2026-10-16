# ListVpcEndpointService

列出VPC终端节点服务

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/nodes/vpc-endpoint-services`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ListVpcEndpointService/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    计数
  records.[N].deprecated
    boolean    已弃用
  records.[N].id
    string    UUID
  records.[N].name
    string    所属租户名称
  records.[N].type
    string    **参数解释**:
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "records": [
    {
      "deprecated": false,
      "id": "622xxx9",
      "name": "cxxx7.csb-isap-pulsar.622xxx9",
      "type": "DATA"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
