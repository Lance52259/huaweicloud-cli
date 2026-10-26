# DeleteNotificationTemplate

该接口用于删除消息通知模板。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/events/notification/templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目id。
    - 删除单个企业项目下通知消息模板，填写企业项目id。
    - 不填，删除默认企业项目下通知消息模板。
  --names.[N]
    required    array<string>    body    待删除的消息通知模板名称列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AOM DeleteNotificationTemplate/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM DeleteNotificationTemplate/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "names": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AOM DeleteNotificationTemplate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
