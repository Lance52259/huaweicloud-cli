# DeleteOpenapiStack

北向调用场景删除实例。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/vapp/v3.0/instances/{{stack_id}}/deletion`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --stack_id
    required    string    path    实例ID。
  --force_delete
    optional    boolean    body    如果自定义的删除操作实施失败，是否强制删除实例。true：强制删除，false：不强制删除。不传该字段时默认为false。
  --params
    optional    string    body    删除实例参数信息，有自定义的删除操作时需要传该参数，JSON结构，最大长度3M。
  --retain_cloud_resource
    optional    boolean    body    删除资源方式。true：保留资源，false：删除资源。不传该字段时默认为false。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS DeleteOpenapiStack --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS DeleteOpenapiStack --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "force_delete": true,
    "params": "value",
    "retain_cloud_resource": true
  },
  "path": {
    "stack_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS DeleteOpenapiStack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "history_task_id": "8e543144-5545-4582-903f-197614278209"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
