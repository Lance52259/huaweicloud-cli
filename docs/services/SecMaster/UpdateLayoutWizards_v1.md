# UpdateLayoutWizards

更新页面

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts/wizards`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud SecMaster UpdateLayoutWizards/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateLayoutWizards/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "layout_wizard_update_pojo_list": [
      {
        "binding_button": [
          {
            "button_id": "value",
            "button_name": "value"
          }
        ],
        "boa_version": "value",
        "create_time": "value",
        "creator_id": "value",
        "description": "value",
        "id": "value",
        "is_binding": true,
        "layout_id": "value",
        "name": "value",
        "project_id": "value",
        "update_time": "value",
        "wizard_json": "value",
        "workspace_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateLayoutWizards/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
