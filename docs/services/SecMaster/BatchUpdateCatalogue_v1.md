# BatchUpdateCatalogue

批量修改自定义目录

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/catalogues/batch-update`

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
  --catalogue_infos.[N].id
    optional    string    body    目录编码
  --catalogue_infos.[N].is_display
    optional    boolean    body    是否显示
  --catalogue_infos.[N].second_alias_en
    optional    string    body    二级目录中文别名
  --catalogue_infos.[N].second_alias_zh
    optional    string    body    二级目录中文别名
  --is_card_area
    optional    boolean    body    是否显示名片区
  --is_navigation
    optional    boolean    body    是否显示面包屑导航
  --landing_page
    optional    string    body    落地页
  --parent_alias_en
    optional    string    body    一级目录中文别名
  --parent_alias_zh
    optional    string    body    一级目录中文别名
  --parent_catalogue
    optional    string    body    一级目录名称
```

## 请求示例

1. 执行 `hcloud SecMaster BatchUpdateCatalogue/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster BatchUpdateCatalogue/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "catalogue_infos": [
      {
        "id": "value",
        "is_display": true,
        "second_alias_en": "value",
        "second_alias_zh": "value"
      }
    ],
    "is_card_area": true,
    "is_navigation": true,
    "landing_page": "value",
    "parent_alias_en": "value",
    "parent_alias_zh": "value",
    "parent_catalogue": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster BatchUpdateCatalogue/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释**:
    错误码
    **取值范围**:
    不涉及
  message
    string    **参数解释**:
    错误描述
    **取值范围**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "message": "success"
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
