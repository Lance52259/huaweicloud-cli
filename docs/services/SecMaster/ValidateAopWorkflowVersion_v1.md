# ValidateAopWorkflowVersion

校验流程版本.

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/validation`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --aopworkflow_id
    required    string    body    **参数解释**:
    流程的ID
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --mode
    required    string    body    **参数解释**:
    流程的校验类型
    - BASIC 基础校验
    - CIRCLE 环路校验
    - APP_PARAMS 参数校验
    
    **约束限制**:
    不涉及        
    **取值范围**:
    - BASIC
    - CIRCLE
    - APP_PARAMS
    
    **默认值**: 
    不涉及
  --taskconfig
    required    string    body    **参数解释**:
    流程拓扑图的参数配置
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
  --taskflow
    required    string    body    **参数解释**:
    流程的拓扑图的BASE64编码
    **约束限制**:
    不涉及        
    **取值范围**:
    不涉及
    **默认值**: 
    不涉及
```

## 请求示例

1. 执行 `hcloud SecMaster ValidateAopWorkflowVersion/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ValidateAopWorkflowVersion/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "aopworkflow_id": "value",
    "mode": "value",
    "taskconfig": "value",
    "taskflow": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster ValidateAopWorkflowVersion/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释**:
    错误码
    **取值范围**:
    不涉及
  message
    string    **参数解释**:
    错误描述
    **取值范围**:
    不涉及
  success
    boolean    **参数解释**:
    是否成功
    **取值范围**:
    - true  成功
    - false 失败
  request_id
    string    **参数解释**:
    请求的ID
    **约束限制**:
    不涉及
  data.mode
    string    **参数解释**:
    流程的校验类型
    - BASIC 基础校验
    - CIRCLE 环路校验
    - APP_PARAMS 参数校验
    
    **取值范围**:
    - BASIC
    - CIRCLE
    - APP_PARAMS
  data.result
    boolean    **参数解释**:
    参数校验结果
    - true 校验成功
    - false 校验失败
    
    **取值范围**:
    - true
    - false
  data.detail
    string    **参数解释**:
    参数校验结果描述
    **取值范围**:
    不涉及，校验失败时给出具体的失败原因说明
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "detail": "Pass",
    "mode": "CIRCLE",
    "result": true
  },
  "message": "",
  "request_id": "",
  "success": true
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
