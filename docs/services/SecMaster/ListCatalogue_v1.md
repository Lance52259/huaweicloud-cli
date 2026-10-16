# ListCatalogue

目录列表查询

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/catalogues/search`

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
    optional    integer    query    **参数解释：**
    偏移量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --analysis_version
    optional    string    body    安全分析版本
  --catalogue_status
    optional    boolean    body    是否内置
  --catalogue_type
    optional    string    body    是否内置
  --layout_name
    optional    string    body    布局名称
  --parent_catalogue
    optional    string    body    一级目录名称
  --publisher_name
    optional    string    body    发布者
  --second_catalogue
    optional    string    body    二级目录名称
```

## 请求示例

1. 执行 `hcloud SecMaster ListCatalogue/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListCatalogue/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "analysis_version": "value",
    "catalogue_status": true,
    "catalogue_type": "value",
    "layout_name": "value",
    "parent_catalogue": "value",
    "publisher_name": "value",
    "second_catalogue": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud SecMaster ListCatalogue/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  data.[N].id
    string    目录id
  data.[N].parent_catalogue
    string    一级目录名称
  data.[N].second_catalogue
    string    二级目录名称
  data.[N].catalogue_status
    boolean    是否内置
  data.[N].catalogue_address
    string    目录地址
  data.[N].layout_id
    string    布局ID
  data.[N].layout_name
    string    布局名称
  data.[N].publisher_name
    string    发布者
  data.[N].is_card_area
    boolean    是否展示名片区
  data.[N].is_display
    boolean    是否展示目录
  data.[N].is_landing_page
    boolean    是否为落地页
  data.[N].is_navigation
    boolean    是否展示面包屑导航
  data.[N].parent_alias_en
    string    一级目录英文别名
  data.[N].parent_alias_zh
    string    一级目录中文别名
  data.[N].second_alias_en
    string    二级目录英文别名
  data.[N].second_alias_zh
    string    二级目录中文别名
  message
    string    响应信息
  request_id
    string    请求ID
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
      "catalogue_address": "/ssa/workspace/soc/custom",
      "id": "01a09270-33c1-4918-ab74-dc746acb8f8d",
      "is_card_area": true,
      "is_display": true,
      "is_landing_page": false,
      "is_navigation": true,
      "layout_id": "7685334e-6fc3-4be1-a8f9-f0cd4cf080dc",
      "layout_name": "test",
      "parent_alias_en": "parent_alias_en",
      "parent_alias_zh": "alias_zh",
      "parent_catalogue": "parent_catalogue",
      "publisher_name": "SCC_InfrastructureSecurityService",
      "second_alias_en": "alias_en",
      "second_alias_zh": "alias_zh",
      "second_catalogue": "second"
    }
  ],
  "message": "Error message"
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
