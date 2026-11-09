# CreatePlaybookAction

创建剧本动作

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/versions/{{version_id}}/actions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --version_id
    required    string    path    剧本版本ID
  --workspace_id
    required    string    path    工作空间ID
  --[N].action_id
    optional    string    body    剧本动作ID
  --[N].action_type
    optional    string    body    **参数解释：**
    动作类型
    - AOP_WORKFLOW    流程
    
    **约束限制：**
    不涉及
    **取值范围：**
    - AOP_WORKFLOW
    
    **默认取值：**
    AOP_WORKFLOW
  --[N].description
    optional    string    body    描述
  --[N].name
    optional    string    body    名称
  --[N].sort_order
    optional    string    body    排序方式
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreatePlaybookAction/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreatePlaybookAction/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "action_type": "AOP_WORKFLOW",
    "description": "This is a description.",
    "name": "名称",
    "sort_order": "string"
  },
  "path": {
    "project_id": "value",
    "version_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster CreatePlaybookAction/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  data.[N].id
    string    剧本流程动作ID
  data.[N].name
    string    流程动作名称
  data.[N].description
    string    描述
  data.[N].action_type
    string    **参数解释：**
    动作类型
    - AOP_WORKFLOW    流程
    
    **约束限制：**
    不涉及
    **取值范围：**
    - AOP_WORKFLOW
    
    **默认取值：**
    AOP_WORKFLOW
  data.[N].action_id
    string    流程ID
  data.[N].playbook_id
    string    剧本ID
  data.[N].playbook_version_id
    string    剧本版本ID
  data.[N].project_id
    string    项目ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "data": [
    {
      "action_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "action_type": "Workflow",
      "description": "This is a description.",
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "name": "name",
      "playbook_id": "string",
      "playbook_version_id": "string",
      "project_id": "string"
    }
  ],
  "message": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
