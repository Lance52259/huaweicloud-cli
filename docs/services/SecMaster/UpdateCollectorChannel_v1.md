# UpdateCollectorChannel

更改采集通道

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/channels/{{channel_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud SecMaster UpdateCollectorChannel/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateCollectorChannel/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "description": "value",
    "group_id": "value",
    "input": [
      {
        "connection_module_id": "value",
        "fields": [
          {
            "connection_module_id": "value",
            "name": "value",
            "other": "value",
            "template_field_id": "value",
            "type": "value",
            "value": "value"
          }
        ],
        "name": "value",
        "template_id": "value"
      }
    ],
    "nodes": [
      {
        "args": [
          {
            "key": "value",
            "value": "value"
          }
        ],
        "node_id": "value",
        "node_status": "value"
      }
    ],
    "output": [
      {
        "connection_module_id": "value",
        "fields": [
          {
            "connection_module_id": "value",
            "name": "value",
            "other": "value",
            "template_field_id": "value",
            "type": "value",
            "value": "value"
          }
        ],
        "name": "value",
        "template_id": "value"
      }
    ],
    "parser_id": "value",
    "title": "value"
  },
  "path": {
    "channel_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateCollectorChannel/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
