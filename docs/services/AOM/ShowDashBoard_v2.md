# ShowDashBoard

该接口用于查询仪表盘详情。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/aom/dashboards/{{dashboard_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目id。获取方式请参见：[获取企业项目ID](aom_04_0024.xml)。 
    -  查询单个企业项目下实例，填写企业项目id。 
    -  查询所有企业项目下实例，填写“all_granted_eps”。
  --dashboard_id
    required    string    path    仪表盘id。
  --version
    required    string    query    仪表盘版本号。
```

## 请求示例

```bash
hcloud AOM ShowDashBoard/v2 --cli-profile=profileName --project_id=value --dashboard_id=value --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_id
    string    项目ID，可以从控制台获取，也可以从调用API处获取。获取方式请参见：[获取项目ID](aom_04_0024.xml)。
  dashboard_type
    string    仪表盘类型。
  dashboard_title
    string    仪表盘名称。
  dashboard_title_en
    string    仪表盘英文名称。
  dashboard_id
    string    仪表盘id。
  version
    string    仪表盘版本。
  enterprise_project_id
    string    仪表盘企业项目id。获取方式请参见：[获取企业项目ID](aom_04_0024.xml)。
  folder_name
    string    仪表盘分组名称。
  folder_id
    string    仪表盘分组id。
  sync_data
    string    待同步的仪表盘数。
  is_create_action
    boolean    是否创建
    - false：更新
    - true：创建
  dashboard_tags.[N].{*}
    string    仪表盘标签。
  is_favorite
    boolean    是否收藏
    - true：收藏
    - false：不收藏
  created
    integer    仪表盘创建时间。
  updated
    integer    仪表盘更新时间。
  created_by
    string    创建仪表盘的账号名称。
  updated_by
    string    更新仪表盘的账号名称。
  charts
    object    仪表盘图表详情。
  templating
    object    仪表盘变量列表。
  display
    boolean    是否展示。
  query_count
    integer    查询总次数。
  time_range
    string    默认查询时间范围。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created": 1719327521188,
  "created_by": "aom_ops_user2",
  "dashboard_id": "f80****4-0**3-4**f-b**9-b****f32f**f",
  "dashboard_tags": [
    {}
  ],
  "dashboard_title": "aom_dashboard",
  "dashboard_type": "dashboard",
  "display": true,
  "enterprise_project_id": "0",
  "folder_name": "仪表盘分组",
  "is_create_action": false,
  "is_favorite": false,
  "project_id": "2a****56cc****7f83****891b****cf",
  "query_count": 0,
  "sync_data": "{\"dashboard_id\":\"f80****4-0**3-4**f-b**9-b****f32f**f\",\"version\":\"v1\",\"folder_id\":null,\"is_create_action\":true}",
  "templating": {},
  "updated": 1719327521188,
  "version": "v1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
