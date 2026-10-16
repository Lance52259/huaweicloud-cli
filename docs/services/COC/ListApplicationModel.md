# ListApplicationModel

查询下一级的子应用、组件、分组。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/application-model/next`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_id
    optional    string    query    应用id。
  --component_id
    optional    string    query    组件id。
  --limit
    optional    integer    query    最大的返回数量。
  --marker
    optional    string    query    分页参数，上一页请求最后一个id。
  --page_no
    optional    integer    query    分页页码。
```

## 请求示例

1. 执行 `hcloud COC ListApplicationModel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListApplicationModel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "application_id": "value",
    "component_id": "value",
    "limit": 1,
    "marker": "value",
    "page_no": 1
  }
}
```

```bash
hcloud COC ListApplicationModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.sub_applications.[N].id
    string    应用id。
  data.sub_applications.[N].name
    string    应用名称。
  data.sub_applications.[N].code
    string    应用code。
  data.sub_applications.[N].description
    string    应用描述。
  data.sub_applications.[N].domain_id
    string    租户id。
  data.sub_applications.[N].parent_id
    string    父节点id。
  data.sub_applications.[N].is_collection
    boolean    **参数解释：**
    是否收藏。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：收藏成功且在我的收藏可以看到收藏应用信息。
    - false：未收藏。
    **默认取值：**
    默认未收藏
  data.sub_applications.[N].path
    string    节点路径。
  data.sub_applications.[N].create_time
    string    创建时间。
  data.sub_applications.[N].update_time
    string    最后修改时间。
  data.components.[N].id
    string    组件id。
  data.components.[N].name
    string    组件名称。
  data.components.[N].code
    string    组件code。
  data.components.[N].domain_id
    string    账号id。
  data.components.[N].application_id
    string    应用id。
  data.components.[N].path
    string    组件节点路径。
  data.groups.[N].id
    string    分组id。
  data.groups.[N].name
    string    分组名称。
  data.groups.[N].code
    string    分组code。
  data.groups.[N].domain_id
    string    账号id。
  data.groups.[N].region_id
    string    区域id。
  data.groups.[N].application_id
    string    应用id。
  data.groups.[N].component_id
    string    组件id。
  data.groups.[N].sync_mode
    string    资源关联方式，MANUAL表示手动，AUTO表示智能。
  data.groups.[N].vendor
    string    厂商（默认RMS，可填RMS/ALI/OTHER）。
  data.groups.[N].sync_rules
    string    智能关联规则。
  data.groups.[N].relation_configurations.[N]
    array<string>    分组配置信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "components": null,
    "groups": null,
    "sub_applications": {
      "code": "6826b1ea5e46017e7b4998de",
      "create_time": "string",
      "description": null,
      "domain_id": "string",
      "id": "6826b1ea5e46017e7b4998de",
      "is_collection": null,
      "name": "测试2_2_2",
      "parent_id": "string",
      "path": "string",
      "update_time": "string"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
