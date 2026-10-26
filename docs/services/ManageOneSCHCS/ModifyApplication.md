# ModifyApplication

编辑应用。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/application/v3.0/applications/{{id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言信息。
  --id
    required    string    path    应用ID。
  --name
    required    string    body    应用名称。
  --project_id
    required    string    body    应用资源空间ID。多个时支持用逗号隔开。
  --attachment_id
    optional    string    body    应用附件ID（已废弃）。
  --attachment_name
    optional    string    body    应用附件名称（已废弃）。
  --attachment_size
    optional    string    body    应用附件大小（已废弃）。
  --description
    optional    string    body    应用描述。
  --enterprise_id
    optional    string    body    配额单元（已废弃）。
  --owner_description.[N]
    optional    array<string>    body    应用责任人描述（长度0-256）。
  --owner_email
    optional    string    body    应用责任人邮箱。
  --owner_name
    optional    string    body    应用责任人。
  --owner_phone
    optional    string    body    应用责任人电话。
  --portal.[N].description
    optional    string    body    描述信息。
  --portal.[N].name
    optional    string    body    名称。
  --supporter_description.[N]
    optional    array<string>    body    应用实施人描述（长度0-256）。
  --supporter_email
    optional    string    body    应用实施邮箱。
  --supporter_name
    optional    string    body    应用实施人。
  --supporter_phone
    optional    string    body    应用实施电话。
  --type_id
    optional    string    body    应用类型ID。
  --vdc_id
    optional    string    body    VDC的ID（长度32，803新增，选择多资源空间必填，803以前的版本默认选择单个资源空间所在的vdc）。
  --version
    optional    string    body    应用版本。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ModifyApplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyApplication --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "attachment_id": "value",
    "attachment_name": "value",
    "attachment_size": "value",
    "description": "value",
    "enterprise_id": "value",
    "name": "value",
    "owner_description": [
      {}
    ],
    "owner_email": "value",
    "owner_name": "value",
    "owner_phone": "value",
    "portal": [
      {
        "description": "value",
        "name": "value"
      }
    ],
    "project_id": "value",
    "supporter_description": [
      {}
    ],
    "supporter_email": "value",
    "supporter_name": "value",
    "supporter_phone": "value",
    "type_id": "value",
    "vdc_id": "value",
    "version": "value"
  },
  "path": {
    "id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ModifyApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
