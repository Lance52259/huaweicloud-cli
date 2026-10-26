# BatchDeleteHosts

批量删除主机集群下的主机。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`POST /v1/resources/host-groups/{{group_id}}/hosts/batch-delete`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    string    path    主机集群id
  --host_id_list.[N]
    optional    array<string>    body    主机id列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy BatchDeleteHosts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy BatchDeleteHosts --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "host_id_list": [
      {}
    ]
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy BatchDeleteHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  result.[N]
    array<string>    返回结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    "450c2301c9ea4d82a6d9a06ce59ba6b4"
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
