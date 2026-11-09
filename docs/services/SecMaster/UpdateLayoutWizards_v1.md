# UpdateLayoutWizards

更新页面

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts/wizards`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --layout_wizard_update_pojo_list.[N].binding_button.[N].button_id
    optional    string    body    按钮id
  --layout_wizard_update_pojo_list.[N].binding_button.[N].button_name
    optional    string    body    按钮名称
  --layout_wizard_update_pojo_list.[N].boa_version
    optional    string    body    BOA底座版本
  --layout_wizard_update_pojo_list.[N].create_time
    optional    string    body    创建时间
  --layout_wizard_update_pojo_list.[N].creator_id
    optional    string    body    创建者ID
  --layout_wizard_update_pojo_list.[N].description
    optional    string    body    描述信息
  --layout_wizard_update_pojo_list.[N].id
    optional    string    body    页面ID
  --layout_wizard_update_pojo_list.[N].is_binding
    optional    boolean    body    是否已绑定按钮
  --layout_wizard_update_pojo_list.[N].layout_id
    optional    string    body    布局ID
  --layout_wizard_update_pojo_list.[N].name
    optional    string    body    页面名称
  --layout_wizard_update_pojo_list.[N].project_id
    optional    string    body    租户ID
  --layout_wizard_update_pojo_list.[N].update_time
    optional    string    body    更新时间
  --layout_wizard_update_pojo_list.[N].wizard_json
    optional    string    body    布局页面相关信息
  --layout_wizard_update_pojo_list.[N].workspace_id
    optional    string    body    工作空间ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateLayoutWizards/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateLayoutWizards/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "layout_wizard_update_pojo_list": [
      {
        "binding_button": [
          {
            "button_id": "123",
            "button_name": "test"
          }
        ],
        "boa_version": "V3",
        "create_time": "2021-01-30T23:00:00Z+0800",
        "creator_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "description": "information",
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "is_binding": true,
        "layout_id": "909494e3-558e-46b6-a9eb-07a8e18ca620",
        "name": "MyXXX",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "update_time": "2021-01-30T23:00:00Z+0800",
        "wizard_json": "{\"items\":[{\"business_id\":\"db9d9381-bf87-40d5-9e83-ae262842cc25\",\"business_type\":\"dataclass\",\"case_sensitived\":false,\"cloud_pack\":\"\",\"cloud_system\":\"\",\"create_time\":\"2021-09-14T17:00:45Z+0800\",\"default_value\":\"\",\"description\":\"\",\"display_type\":\"button\",\"extra_json\":\"{\\\"style\\\":{\\\"id\\\":\\\"Process\\\",\\\"label\\\":\\\"test\\\"},\\\"method\\\":{\\\"approve_role\\\":\\\"SOC_SOAR_Checker\\\",\\\"create_time\\\":\\\"2021-09-14T16:47:27Z+0800\\\",\\\"creator_id\\\":\\\"4185bbd2-9d18-4362-92cb-46df0b24fe4e\\\",\\\"dataclass_id\\\":\\\"db9d9381-bf87-40d5-9e83-ae262842cc25\\\",\\\"dataclass_name\\\":\\\"PyHttpTest\\\",\\\"description\\\":\\\"\\\",\\\"edit_role\\\":\\\"4185bbd2-9d18-4362-92cb-46df0b24fe4e\\\",\\\"enabled\\\":true,\\\"favorite\\\":{\\\"id\\\":\\\"\\\",\\\"parent_id\\\":\\\"\\\",\\\"sort_order\\\":0,\\\"type\\\":null},\\\"id\\\":\\\"efc24955-622d-4c29-9200-3e6fede82634\\\",\\\"name\\\":\\\"PYHTTPFLOW\\\",\\\"owner_id\\\":\\\"\\\",\\\"project_id\\\":\\\"4185bbd2-9d18-4362-92cb-46df0b24fe4e\\\",\\\"update_time\\\":\\\"2021-09-14T17:00:07Z+0800\\\",\\\"use_role\\\":\\\"4185bbd2-9d18-4362-92cb-46df0b24fe4e\\\",\\\"version\\\":\\\"v1\\\",\\\"version_id\\\":\\\"a0610bd3-345f-48be-86de-1d515e2f4c84\\\",\\\"workspace_id\\\":\\\"85929f39-a8ae-4cb0-84e8-1c372c81dd23\\\"},\\\"inputParams\\\":[],\\\"outputParams\\\":[]}\",\"field_key\":\"but\",\"field_name\":\"button\",\"field_tooltip\":\"\",\"field_type\":\"Any\",\"id\":\"3bf72d2a-c150-4573-967a-cd5fb592dc44\",\"iu_type\":null,\"json_schema\":\"\",\"name\":\"\",\"readonly\":false,\"required\":false,\"searchable\":false,\"update_time\":\"2021-09-14T17:00:45Z+0800\",\"used_by\":\"dataclass\",\"visible\":true,\"typeName\":\"test\",\"elementId\":\"layout_canvas_element_0\",\"index\":0,\"startCol\":0,\"endCol\":2,\"height\":1}]}",
        "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca620"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateLayoutWizards/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  data.[N].create_time
    string    创建时间
  data.[N].creator_id
    string    创建者ID
  data.[N].description
    string    描述信息
  data.[N].en_description
    string    英文描述
  data.[N].id
    string    页面ID
  data.[N].wizard_json
    string    布局页面相关信息
  data.[N].name
    string    页面名称
  data.[N].en_name
    string    英文名称
  data.[N].update_time
    string    更新时间
  data.[N].project_id
    string    租户ID
  data.[N].workspace_id
    string    工作空间ID
  data.[N].is_binding
    boolean    是否已绑定按钮
  data.[N].binding_button.[N].button_id
    string    按钮id
  data.[N].binding_button.[N].button_name
    string    按钮名称
  data.[N].is_built_in
    boolean    是否为系统页面
  data.[N].boa_version
    string    BOA底座版本
  data.[N].version
    string    安全云脑版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": [
    {
      "id": "7f058f3a-f954-4506-80ea-c60872000b1b",
      "name": "batchClose",
      "workspace_id": "7f058f3a-f954-4506-80ea-c60872000b1b"
    }
  ]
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
