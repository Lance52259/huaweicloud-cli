# ModifyApplicationInstance

编辑应用V2.0。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/application/v5.0/applications/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --id
    required    string    path    应用ID。
  --architecture
    required    string    body    应用平台（长度32）。
  --display_name
    required    string    body    显示名称（长度1-64）。
  --enterprise_project_id
    required    string    body    企业项目（长度36）。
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
  --project_id
    optional    string    body    应用资源空间ID。多个时支持用逗号隔开，默认最大50个。
  --tags.[N].key
    optional    string    body    键。
  --tags.[N].value
    optional    string    body    键值。
  --type_id
    optional    string    body    应用类型ID（长度32，修改应用类型会导致该应用下所有组件的组件类型被置空）。
  --version
    optional    string    body    应用版本（长度0-64）。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ModifyApplicationInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyApplicationInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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
    "project_id": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "type_id": "value",
    "vdc_id": "value",
    "version": "value"
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyApplicationInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
