# DeleteSchedule

用户通过北向接口删除边缘节点上调度计划

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/schedules/{{schedule_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    边缘节点ID
  --schedule_id
    required    string    path    调度计划id
```

## 请求示例

```bash
hcloud IoTEdge DeleteSchedule/v2 --cli-profile=profileName --project_id=value --edge_node_id=value --schedule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
