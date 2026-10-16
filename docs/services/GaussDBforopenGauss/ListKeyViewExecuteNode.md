# ListKeyViewExecuteNode

查询该实例下可用于执行会话查杀功能的节点 (非日志类型的CN或DN节点) 和其所包含的CN、DN组件信息。该接口是会话查杀功能的前提，其返回值中的每一对节点和组件ID是后续查杀会话接口的入参。


- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/key-view-execute-node`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --
    optional    object    body    -
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListKeyViewExecuteNode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListKeyViewExecuteNode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListKeyViewExecuteNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  nodes.[N].node_id
    string    **参数解释**:
    节点ID。
    **取值范围**:
    不涉及。
  nodes.[N].node_name
    string    **参数解释**:
    节点名称。
    **取值范围**:
    不涉及。
  nodes.[N].role
    string    **参数解释**:
    节点角色。
    **取值范围**:
    - master：主节点。
    - slave：备节点。
    - secondary：日志节点。
    - readreplica：只读节点。
  nodes.[N].type
    string    **参数解释**:
    节点类型。
    **取值范围**:
    - CN：CN组件。
    - DN：DN组件。
  nodes.[N].distributed_id
    string    **参数解释**:
    分布ID。
    **取值范围**:
    不涉及。
  nodes.[N].component_id
    string    **参数解释**:
    组件ID。
    **取值范围**:
    不涉及。
  nodes.[N].detail
    string    **参数解释**:
    描述信息。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "nodes": [
    {
      "component_id": "dn_6001",
      "detail": "Normal",
      "distributed_id": "60011",
      "node_id": "faed3373b25a46c99c5897681ffcb285no14",
      "node_name": "gauss-cdd_root_0",
      "role": "master",
      "type": "DN"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
