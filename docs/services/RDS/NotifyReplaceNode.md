# NotifyReplaceNode

备机顶替只读节点。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/replace-node`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    只读实例ID。
  --instance_id
    required    string    body    只读实例ID。
  --node_id
    required    string    body    只读实例的节点ID。
  --replace_action
    required    string    body    替换动作，取值范围：
    REPLACE: 节点顶替
    REPLACE_ROLLBACK: 节点顶替回切
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS NotifyReplaceNode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS NotifyReplaceNode --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_id": "value",
    "node_id": "value",
    "replace_action": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS NotifyReplaceNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "5a7a69c429aa41b8a565c9a4995afea0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
