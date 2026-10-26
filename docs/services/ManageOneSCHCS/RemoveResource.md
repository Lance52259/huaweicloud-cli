# RemoveResource

从应用中移除资源。（支持ecs,bms）（已废弃，请使用新接口：/application/v3.1/applications/{application_id}/remove-resources）

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/application/v3.0/applications/{{application_id}}/remove-resources`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言信息。
  --application_id
    required    string    path    应用ID。
  --resources.[N].id
    required    string    body    资源实例ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS RemoveResource --cli-profile=profileName --application_id=value --resources.[N].id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "5aa3a00b-bade-4473-b147-d73a6cfcb212"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
