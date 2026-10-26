# ShowInstanceNodesInfo

获取实例节点信息

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instance/get-instance-nodes-info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --all_nodes
    optional    string    query    -
  --engine_type
    optional    string    query    数据库引擎类型
  --instance_id
    optional    string    query    实例ID
  --show_hidden_nodes
    optional    string    query    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ShowInstanceNodesInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowInstanceNodesInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "all_nodes": "value",
    "engine_type": "value",
    "instance_id": "value",
    "show_hidden_nodes": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ShowInstanceNodesInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    实例ID
  instance_name
    string    实例名称
  nodes.[N].id
    string    节点ID
  nodes.[N].name
    string    节点名
  nodes.[N].role
    string    节点角色
  nodes.[N].status
    string    节点状态
  nodes.[N].type
    string    节点类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
