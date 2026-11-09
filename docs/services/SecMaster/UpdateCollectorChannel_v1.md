# UpdateCollectorChannel

更改采集通道

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/channels/{{channel_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --channel_id
    required    string    path    采集通道ID
  --workspace_id
    required    string    path    工作空间ID
  --group_id
    required    string    body    UUID
  --parser_id
    required    string    body    UUID
  --title
    required    string    body    相关标题
  --action
    optional    string    body    **参数解释**:
    节点运行状态的监控
    - START 开始
    - STOP 停止
    - REMOVE 移除
    - RESTART 重启
    - REFRESH 刷新
    - INSTALL 安装
    
    **约束限制**
    不涉及
    **取值范围**:
    - START
    - STOP
    - REMOVE
    - RESTART
    - REFRESH
    - INSTALL
    
    **默认值**
    不涉及
  --description
    optional    string    body    描述信息
  --input.[N].connection_module_id
    optional    string    body    UUID
  --input.[N].fields.[N].connection_module_id
    optional    string    body    UUID
  --input.[N].fields.[N].name
    optional    string    body    名称
  --input.[N].fields.[N].other
    optional    string    body    其他信息
  --input.[N].fields.[N].template_field_id
    optional    string    body    UUID
  --input.[N].fields.[N].type
    optional    string    body    类型
  --input.[N].fields.[N].value
    optional    string    body    值
  --input.[N].name
    optional    string    body    名称
  --input.[N].template_id
    optional    string    body    UUID
  --nodes.[N].args.[N].key
    optional    string    body    键
  --nodes.[N].args.[N].value
    optional    string    body    值
  --nodes.[N].node_id
    optional    string    body    UUID
  --nodes.[N].node_status
    optional    string    body    **参数解释**:
    节点状态
    - RUN 运行
    - STOP 停止
    
    **约束限制**
    不涉及
    **取值范围**:
    - RUN
    - STOP
    
    **默认值**
    不涉及
  --output.[N].connection_module_id
    optional    string    body    UUID
  --output.[N].fields.[N].connection_module_id
    optional    string    body    UUID
  --output.[N].fields.[N].name
    optional    string    body    名称
  --output.[N].fields.[N].other
    optional    string    body    其他信息
  --output.[N].fields.[N].template_field_id
    optional    string    body    UUID
  --output.[N].fields.[N].type
    optional    string    body    类型
  --output.[N].fields.[N].value
    optional    string    body    值
  --output.[N].name
    optional    string    body    名称
  --output.[N].template_id
    optional    string    body    UUID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateCollectorChannel/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateCollectorChannel/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "START",
    "description": "description",
    "group_id": "00000000-0000-0000-0000-000000000000",
    "input": [
      {
        "connection_module_id": "00000000-0000-0000-0000-000000000000",
        "fields": [
          {
            "connection_module_id": "00000000-0000-0000-0000-000000000000",
            "name": "string",
            "other": "string",
            "template_field_id": "00000000-0000-0000-0000-000000000000",
            "type": "string",
            "value": "string"
          }
        ],
        "name": "string",
        "template_id": "00000000-0000-0000-0000-000000000000"
      }
    ],
    "nodes": [
      {
        "args": [
          {
            "key": "string",
            "value": "string"
          }
        ],
        "node_id": "00000000-0000-0000-0000-000000000000",
        "node_status": "RUN"
      }
    ],
    "output": [
      {
        "connection_module_id": "00000000-0000-0000-0000-000000000000",
        "fields": [
          {
            "connection_module_id": "00000000-0000-0000-0000-000000000000",
            "name": "string",
            "other": "string",
            "template_field_id": "00000000-0000-0000-0000-000000000000",
            "type": "string",
            "value": "string"
          }
        ],
        "name": "string",
        "template_id": "00000000-0000-0000-0000-000000000000"
      }
    ],
    "parser_id": "00000000-0000-0000-0000-000000000000",
    "title": "Test Title"
  },
  "path": {
    "channel_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateCollectorChannel/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
