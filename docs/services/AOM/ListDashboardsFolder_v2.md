# ListDashboardsFolder

该接口用于查询仪表盘分组列表。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/aom/dashboards-folder`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目id。获取方式请参见：[获取企业项目ID](aom_04_0024.xml)。
    - 查询单个企业项目下实例，填写企业项目id。
    - 查询所有企业项目下实例，填写“all_granted_eps”。
```

## 请求示例

```bash
hcloud AOM ListDashboardsFolder/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].created
    integer    仪表盘分组创建时间。
  [N].updated
    integer    仪表盘分组更新时间。
  [N].created_by
    string    仪表盘分组创建账号。
  [N].dashboard_ids.[N]
    array<string>    仪表盘分组下仪表盘id列表。
  [N].display
    boolean    是否展示仪表盘分组。
  [N].enterprise_project_id
    string    企业项目id。获取方式请参见：[获取企业项目ID](aom_04_0024.xml)。
  [N].folder_id
    string    仪表盘分组id。
  [N].folder_title
    string    仪表盘分组名称。
  [N].folder_title_en
    string    仪表盘分组英文名称。
  [N].is_template
    boolean    仪表盘分组是否为默认仪表盘分组。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "created": 1712474334896,
    "dashboard_ids": [
      "07994ceb-****-****-****-1e****3d****"
    ],
    "display": true,
    "enterprise_project_id": "0",
    "folder_id": "16ea61ea-**-****-****-cd****a3190a",
    "folder_title": "仪表盘",
    "folder_title_en": "Historical Dashboards",
    "is_template": false,
    "updated": 0
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
