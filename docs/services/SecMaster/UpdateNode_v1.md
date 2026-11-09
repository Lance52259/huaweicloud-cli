# UpdateNode

更新节点信息

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/nodes/{{node_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --node_id
    required    string    path    节点ID
  --workspace_id
    required    string    path    工作空间ID
  --custom_label
    optional    string    body    自定义标签
  --data_center
    optional    string    body    数据中心
  --description
    optional    string    body    描述
  --maintainer
    optional    string    body    维护人
  --network_plane
    optional    string    body    网络平面
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateNode/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateNode/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "custom_label": "siteMonitor-m2h6",
    "data_center": "Option 1",
    "description": "描述信息",
    "maintainer": "user name (00123456)",
    "network_plane": "Option 1"
  },
  "path": {
    "node_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateNode/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    结果状态.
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
