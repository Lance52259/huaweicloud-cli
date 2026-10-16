# ListLayoutWizards

查询所有页面

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/layouts/{{layout_id}}/wizards`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --limit
    optional    integer    query    **参数解释：**
    数据量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --offset
    optional    integer    query    分页
  --sort_dir
    optional    string    query    **参数解释：**
    排序顺序
    - ASC：升序
    - DESC：降序
    
    **约束限制：**
    不涉及
    **取值范围：**
    - ASC：升序
    - DESC：降序
    
    **默认取值：**
    DESC
  --sort_key
    optional    string    query    **参数解释：**
    排序字段，
    - create_time：创建时间
    - update_time：更新时间
    
    **约束限制：**
    不涉及
    **取值范围：**
    - create_time
    - update_time
    
    **默认取值：**
    create_time
```

## 请求示例

1. 执行 `hcloud SecMaster ListLayoutWizards/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListLayoutWizards/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "layout_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud SecMaster ListLayoutWizards/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  message
    string    响应信息
  offset
    integer    分页
  request_id
    string    请求ID
  limit
    integer    每页个数
  success
    boolean    是否响应成功
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": [
    {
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
    }
  ],
  "limit": 2,
  "message": "Error message",
  "offset": 1,
  "success": true,
  "total": 41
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
