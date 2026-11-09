# CancelConnectionProcess

Kill进程

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/connections/{{connection_id}}/instance/kill-process`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --process_ids.[N]
    required    array<string>    body    查杀会话的ID列表
  --kill_all
    optional    boolean    body    是否查杀全部会话
  --node_id
    optional    string    body    实例节点ID，实例节点的唯一标识
  --node_role
    optional    string    body    实例节点类型（master：主节点，slave：副节点，readreplica：只读节点）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS CancelConnectionProcess --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS CancelConnectionProcess --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "kill_all": false,
    "node_id": "node-123",
    "node_role": "master",
    "process_ids": [
      {}
    ]
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS CancelConnectionProcess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    查杀的会话的数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
