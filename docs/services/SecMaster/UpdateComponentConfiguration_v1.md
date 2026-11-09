# UpdateComponentConfiguration

点击保存按钮

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/components/{{component_id}}/configurations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --component_id
    required    string    path    组件id
  --workspace_id
    required    string    path    工作空间id
  --configuration.[N].config_status
    optional    string    body    **参数解释**:
    节点部署状态
    - UN_SAVED 待保存
    - SAVE_AND_UN_APPLY 待应用
    - MOVE_AND_UN_APPLY 待移除
    - APPLYING 应用中
    - FAIL_APPLY 应用失败
    - APPLIED 应用完成
    
    **约束限制**
    不涉及
    **取值范围**:
    - UN_SAVED
    - SAVE_AND_UN_APPLY
    - MOVE_AND_UN_APPLY
    - APPLYING
    - FAIL_APPLY
    - APPLIED
    
    **默认值**
    不涉及
  --configuration.[N].list.[N].file_name
    optional    string    body    文件名称
  --configuration.[N].list.[N].file_type
    optional    string    body    **参数解释**:
    文件类型
    - JVM JVM配置文件类型
    - LOG4J2 Log4j2日志配置文件类型
    - YML YAML配置文件类型
    
    **约束限制**
    不涉及
    **取值范围**:
    - JVM
    - LOG4J2
    - YML 
    
    **默认值**
    不涉及
  --configuration.[N].list.[N].node_id
    optional    string    body    节点ID
  --configuration.[N].list.[N].param.{*}
    optional    string    body    参数
  --configuration.[N].list.[N].type
    optional    string    body    **参数解释**:
    配置类型
    - HISTORY 历史版本
    - CURRENT_SAVE 当前保存
    - CURRENT_APPLY 当前使用
    
    **约束限制**
    不涉及
    **取值范围**:
    - HISTORY
    - CURRENT_SAVE
    - CURRENT_APPLY
    
    **默认值**
    不涉及
  --configuration.[N].node_id
    optional    string    body    节点ID
  --configuration.[N].node_name
    optional    string    body    节点名称
  --configuration.[N].specification
    optional    string    body    规范
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateComponentConfiguration/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateComponentConfiguration/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "configuration": [
      {
        "config_status": "UN_SAVED",
        "list": [
          {
            "file_name": "string",
            "file_type": "JVM",
            "node_id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
            "param": {
              "{*}": "value"
            },
            "type": "HISTORY"
          }
        ],
        "node_id": "00000000-0000-0000-0000-000000000000",
        "node_name": "string",
        "specification": "string"
      }
    ]
  },
  "path": {
    "component_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateComponentConfiguration/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    结果详情
  result
    string    结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
