# CreateAopWorkflowVersionApprovel

审核流程版本

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/versions/{{version_id}}/approval`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --version_id
    required    string    path    **参数解释**:
    流程版本ID
    **取值范围**:
    不涉及
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --content
    required    string    body    **参数解释**:
    流程的审核意见
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --result
    required    string    body    **参数解释**:
    流程的审核结果
    - PASS 通过
    - UN_PASS 拒绝
    
    **约束限制**:
    不涉及        
    **取值范围**:
    - PASS
    - UN_PASS
    
    **默认值**: 
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateAopWorkflowVersionApprovel/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateAopWorkflowVersionApprovel/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "content": "value",
    "result": "value"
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
hcloud SecMaster CreateAopWorkflowVersionApprovel/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    响应消息
  data.result
    string    **参数解释**:
    流程的审核结果
    - PASS 通过
    - UN_PASS 拒绝
    
    **约束限制**:
    不涉及        
    **取值范围**:
    - PASS
    - UN_PASS
    
    **默认值**: 
    不涉及
  data.content
    string    **参数解释**:
    流程的审核意见
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "content": "reject reason",
    "result": "UN_PASS"
  },
  "message": ""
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
