# CreateLayoutWizard

创建页面

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts/{{layout_id}}/wizards`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --layout_id
    required    string    path    布局ID
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --binding_button.[N].button_id
    optional    string    body    按钮id
  --binding_button.[N].button_name
    optional    string    body    按钮名称
  --boa_version
    optional    string    body    BOA底座版本
  --description
    optional    string    body    描述
  --id
    optional    string    body    页面ID
  --is_binding
    optional    boolean    body    是否已绑定按钮
  --layout_id
    optional    string    body    布局ID
  --name
    optional    string    body    页面名称
  --project_id
    optional    string    body    租户ID
  --wizard_json
    optional    string    body    布局页面相关信息
  --workspace_id
    optional    string    body    工作空间ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateLayoutWizard/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateLayoutWizard/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "binding_button": [
      {
        "button_id": "123",
        "button_name": "test"
      }
    ],
    "boa_version": "V3",
    "description": "test",
    "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "is_binding": true,
    "layout_id": "909494e3-558e-46b6-a9eb-07a8e18ca620",
    "name": "MyXXX",
    "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "wizard_json": "{\"items\":[{\"business_id\":\"db9d9381-bf87-40d5-9e83-ae262842cc25\",\"business_type\":\"dataclass\",\"case_sensitived\":false,\"cloud_pack\":\"\",\"cloud_system\":\"\",\"create_time\":\"2021-09-14T17:00:45Z+0800\",\"default_value\":\"\",\"description\":\"\",\"display_type\":\"button\",\"extra_json\":\"{\\\"style\\\":{\\\"id\\\":\\\"Process\\\",\\\"label\\\":\\\"test\\\"},\\\"method\\\":{\\\"approve_role\\\":\\\"SOC_SOAR_Checker\\\",\\\"create_time\\\":\\\"2021-09-14T16:47:27Z+0800\\\",\\\"creator_id\\\":\\\"4185bbd2-9d18-4362-92cb-46df0b24fe4e\\\",\\\"dataclass_id\\\":\\\"db9d9381-bf87-40d5-9e83-ae262842cc25\\\",\\\"dataclass_name\\\":\\\"PyHttpTest\\\",\\\"description\\\":\\\"\\\",\\\"edit_role\\\":\\\"4185bbd2-9d18-4362-92cb-46df0b24fe4e\\\",\\\"enabled\\\":true,\\\"favorite\\\":{\\\"id\\\":\\\"\\\",\\\"parent_id\\\":\\\"\\\",\\\"sort_order\\\":0,\\\"type\\\":null},\\\"id\\\":\\\"efc24955-622d-4c29-9200-3e6fede82634\\\",\\\"name\\\":\\\"PYHTTPFLOW\\\",\\\"owner_id\\\":\\\"\\\",\\\"project_id\\\":\\\"4185bbd2-9d18-4362-92cb-46df0b24fe4e\\\",\\\"update_time\\\":\\\"2021-09-14T17:00:07Z+0800\\\",\\\"use_role\\\":\\\"4185bbd2-9d18-4362-92cb-46df0b24fe4e\\\",\\\"version\\\":\\\"v1\\\",\\\"version_id\\\":\\\"a0610bd3-345f-48be-86de-1d515e2f4c84\\\",\\\"workspace_id\\\":\\\"85929f39-a8ae-4cb0-84e8-1c372c81dd23\\\"},\\\"inputParams\\\":[],\\\"outputParams\\\":[]}\",\"field_key\":\"but\",\"field_name\":\"button\",\"field_tooltip\":\"\",\"field_type\":\"Any\",\"id\":\"3bf72d2a-c150-4573-967a-cd5fb592dc44\",\"iu_type\":null,\"json_schema\":\"\",\"name\":\"\",\"readonly\":false,\"required\":false,\"searchable\":false,\"update_time\":\"2021-09-14T17:00:45Z+0800\",\"used_by\":\"dataclass\",\"visible\":true,\"typeName\":\"test\",\"elementId\":\"layout_canvas_element_0\",\"index\":0,\"startCol\":0,\"endCol\":2,\"height\":1}]}",
    "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca620"
  },
  "path": {
    "layout_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster CreateLayoutWizard/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  request_id
    string    请求ID
  success
    boolean    请求结果
  data.create_time
    string    创建时间
  data.creator_id
    string    创建者ID
  data.description
    string    描述信息
  data.en_description
    string    英文描述
  data.id
    string    页面ID
  data.wizard_json
    string    布局页面相关信息
  data.name
    string    页面名称
  data.en_name
    string    英文名称
  data.update_time
    string    更新时间
  data.project_id
    string    租户ID
  data.workspace_id
    string    工作空间ID
  data.is_binding
    boolean    是否已绑定按钮
  data.binding_button.[N].button_id
    string    按钮id
  data.binding_button.[N].button_name
    string    按钮名称
  data.is_built_in
    boolean    是否为系统页面
  data.boa_version
    string    BOA底座版本
  data.version
    string    安全云脑版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": {
    "boa_version": "v3",
    "create_time": "2025-06-30T20:01:25Z+0800",
    "creator_id": "system",
    "description": "domain",
    "en_description": "Built-in,Domain",
    "en_name": "Domain",
    "id": "fc574642-7a4d-32bb-bb6f-ddcfb74624d9",
    "is_binding": true,
    "project_id": "25895222e8744afa985c93dab6341da6",
    "update_time": "2025-06-30T20:01:25Z+0800",
    "version": "25.2.0",
    "wizard_json": "test",
    "workspace_id": "7e0f8248-5799-465e-9d94-9ff07f4b800d"
  },
  "message": "Error message",
  "success": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
