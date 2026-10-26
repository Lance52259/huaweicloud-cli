# UpdateWorkspace

更新Workspace

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`PUT /v1/workspaces/{{workspace_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    工作空间ID
  --description
    optional    string    body    描述。用户输入的描述，最长为255个字符。
  --metastore_id
    optional    string    body    Metastore信息，LakeFormation服务的实例Id，即MetaStoreId。
  --name
    optional    string    body    工作空间名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric UpdateWorkspace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric UpdateWorkspace --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "value",
    "metastore_id": "value",
    "name": "value"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabric UpdateWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
