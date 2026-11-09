# UpdateDeploymentGroup

根据主机集群id修改主机集群信息。该接口于2024年9月30日后不再维护。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`PUT /v2/host-groups/{{group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    string    path    主机集群id
  --name
    required    string    body    主机集群名
  --auto_connection_test_switch
    optional    integer    body    自动测试功能已下架，该字段已失效
  --description
    optional    string    body    描述
  --slave_cluster_id
    optional    string    body    自定义slave资源池id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy UpdateDeploymentGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy UpdateDeploymentGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto_connection_test_switch": "0",
    "description": "这是一个描述",
    "name": "test",
    "slave_cluster_id": "9fee11a3722749598cd8468311e082d9"
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy UpdateDeploymentGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_id
    string    主机集群id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_id": "f3938bd63e354d2bb9d9cf7b5dc3bf95"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
