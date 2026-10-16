# ListApplicationView

查询应用、组件、分组名称列表。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/application-view/search`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    **参数解释：**
    分页查询每页显示的条目数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    自定义，在1-500范围。
    **默认取值：**
    不涉及。
  --code_list
    optional    array<string>    query    **参数解释：**
    应用、组件、分组code组成。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --is_collection
    optional    boolean    query    **参数解释：**
    是否收藏。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：在我的收藏去查询应用、组件、分组，默认为true。
    - false：在全部应用中查询应用、组件、分组，可以不传。
    **默认取值：**
    默认未收藏。
  --marker
    optional    string    query    **参数解释：**
    分页参数，上一页请求最后一个id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --name_like
    optional    string    query    **参数解释：**
    名称模糊匹配，支持模糊查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --page_no
    optional    integer    query    **参数解释：**
    分页页码。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud COC ListApplicationView --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListApplicationView --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "code_list": [
      "value1"
    ],
    "is_collection": true,
    "limit": 1,
    "marker": "value",
    "name_like": "value",
    "page_no": 1
  }
}
```

```bash
hcloud COC ListApplicationView --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].id
    string    **参数解释：**
    CMDB分配的uuid。
    **取值范围：**
    不涉及。
  data.[N].name
    string    **参数解释：**
    应用或分组或组件的名称。
    **取值范围：**
    字符串，长度在[3,50]之间。
  data.[N].code
    string    **参数解释：**
    应用或分组或组件code。
    **取值范围：**
    字符串，长度在[3,50]之间。
  data.[N].type
    string    **参数解释：**
    应用或分组或组件。
    **取值范围：**
    不涉及。
  data.[N].parent_id
    string    **参数解释：**
    父节点id，即查询结果所在路径的父节点id。
    **取值范围：**
    字符串，长度24。
  data.[N].component_id
    string    **参数解释：**
    组件id。
    **取值范围：**
    字符串，长度24。
  data.[N].application_id
    string    **参数解释：**
    应用id。
    **取值范围：**
    字符串，长度24。
  data.[N].path
    string    **参数解释：**
    节点所在路径，由应用，组件，分组等id组成。
    **取值范围：**
    不涉及。
  data.[N].vendor
    string    **参数解释：**
    云厂商信息。
    **取值范围：**
    - RMS：华为云厂商。
    - ALI：阿里云厂商。
    - OTHER：其他厂商。
  data.[N].related_domain_id
    string    **参数解释：**
    跨账号资源所属的domainId。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "application_id": "686386a9521f2d5e06e41de8",
      "code": "6863870e521f2d5e06e41deb",
      "component_id": null,
      "id": "6863870e521f2d5e06e41deb",
      "name": "test组件_test55",
      "parent_id": "686386a9521f2d5e06e41de8",
      "path": "686386a9521f2d5e06e41de8.6863870e521f2d5e06e41deb",
      "related_domain_id": null,
      "type": "component",
      "vendor": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
