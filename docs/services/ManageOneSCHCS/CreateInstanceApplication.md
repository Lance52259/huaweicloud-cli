# CreateInstanceApplication

创建应用V2.0。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/application/v5.0/applications`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言信息。
  --architecture
    required    string    body    应用平台（长度32）。
  --display_name
    required    string    body    显示名称（长度1-64）。
  --enterprise_project_id
    required    string    body    企业项目（长度36）。
  --name
    required    string    body    应用标识（长度1-64）。
  --project_id
    required    string    body    应用资源空间ID。多个时支持用逗号隔开，默认最大50个。
  --vdc_id
    required    string    body    VDC的ID（长度36，803新增，选择多资源空间必填，803以前的版本默认选择单个资源空间所在的vdc）。
  --additional_attributes.[N].description
    optional    string    body    描述信息。
  --additional_attributes.[N].name
    optional    string    body    名称。
  --app_member.[N].description
    optional    string    body    描述信息。
  --app_member.[N].email
    optional    string    body    邮箱。
  --app_member.[N].name
    optional    string    body    姓名。
  --app_member.[N].phone
    optional    string    body    电话。
  --app_member.[N].type
    optional    string    body    类型,负责人-INCHARGER，实施人-SUPPORTER
  --attachment_info.[N].attachment_id
    optional    string    body    附件id。
  --attachment_info.[N].name
    optional    string    body    附件名称。
  --attachment_info.[N].size
    optional    string    body    大小。
  --description
    optional    string    body    应用描述（长度0-256）。
  --environment_group_id
    optional    string    body    关联环境组标识（长度36）。
  --region_id
    optional    string    body    区域id（长度0-64）。
  --tags.[N].key
    optional    string    body    键。
  --tags.[N].value
    optional    string    body    键值。
  --type_id
    optional    string    body    应用类型ID（长度32）。
  --version
    optional    string    body    应用版本（长度0-64）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS CreateInstanceApplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateInstanceApplication --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "additional_attributes": [
      {
        "description": "value",
        "name": "value"
      }
    ],
    "app_member": [
      {
        "description": "value",
        "email": "value",
        "name": "value",
        "phone": "value",
        "type": "value"
      }
    ],
    "architecture": "value",
    "attachment_info": [
      {
        "attachment_id": "value",
        "name": "value",
        "size": "value"
      }
    ],
    "description": "value",
    "display_name": "value",
    "enterprise_project_id": "value",
    "environment_group_id": "value",
    "name": "value",
    "project_id": "value",
    "region_id": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "type_id": "value",
    "vdc_id": "value",
    "version": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS CreateInstanceApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "81CA72186F4D381289AE53EAFEEACC9C"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
