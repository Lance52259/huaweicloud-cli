# ShowBusinessAssetsStatistic

获取业务资产统计信息

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/asset/statistic/assets/business-assets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --limit
    optional    integer    query    分页参数，每页数量，默认查询所有
  --offset
    optional    integer    query    分页参数，查询偏移量，默认查询所有
```

## 请求示例

```bash
hcloud DataArtsStudio ShowBusinessAssetsStatistic --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    主题域分组的总数
  subject_area_group_statistics.[N].subject_area_group_name
    string    主题域分组名称
  subject_area_group_statistics.[N].subject_area_group_name_en
    string    主题域分组英文名称
  subject_area_group_statistics.[N].subject_area_group_guid
    string    主题域分组的guid
  subject_area_group_statistics.[N].ordinal
    integer    主题域分组序号
  subject_area_group_statistics.[N].subject_area_count
    integer    主题总数
  subject_area_group_statistics.[N].business_object_count
    integer    业务对象总数
  subject_area_group_statistics.[N].logic_entity_count
    integer    逻辑实体总数
  subject_area_group_statistics.[N].subject_area_statistics.[N].subject_area_name
    string    主题名称
  subject_area_group_statistics.[N].subject_area_statistics.[N].subject_area_guid
    string    主题的guid
  subject_area_group_statistics.[N].subject_area_statistics.[N].ordinal
    integer    主题序号
  subject_area_group_statistics.[N].subject_area_statistics.[N].business_object_count
    integer    业务对象总数
  subject_area_group_statistics.[N].subject_area_statistics.[N].logic_entity_count
    integer    逻辑实体总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "subject_area_group_statistics": [
    {
      "business_object_count": 1,
      "logic_entity_count": 1,
      "ordinal": 1,
      "subject_area_count": 1,
      "subject_area_group_guid": "ea60986c-7de3-4743-9ae3-2b3d8b030366",
      "subject_area_group_name": "subject_area_group",
      "subject_area_group_name_en": "subject_area_group",
      "subject_area_statistics": [
        {
          "business_object_count": 1,
          "logic_entity_count": 1,
          "ordinal": 1,
          "subject_area_guid": "e80d6b75-83a9-40aa-b621-59188690d28a",
          "subject_area_name": "subject_area"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
