# ListApps

本接口用于获取租户在工业数字模型驱动引擎（Industrial Digital Model Engine，简称iDME）的应用清单。

- 云服务：iDME（iDME）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --page_num
    optional    integer    query    页码
  --page_size
    optional    integer    query    当前页大小
```

## 请求示例

```bash
hcloud iDME ListApps --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_num
    integer    分页查询时，每页最多展示的记录数。
  page_size
    integer    分页查询的页数。
  total_size
    integer    总共条数。
  total_pages
    integer    总页数。
  result.[N].id
    string    应用ID。
  result.[N].project_id
    string    项目ID。
  result.[N].mark_for_delete
    integer    删除标记。
    - 0：未删除
    - 1：删除
  result.[N].create_by
    string    创建人。
  result.[N].create_time
    integer    创建时间。
  result.[N].update_by
    string    更新人。
  result.[N].update_time
    integer    更新时间。
  result.[N].name_cn
    string    应用的中文名称。
  result.[N].name_en
    string    应用的英文名称。
  result.[N].desc_cn
    string    应用的中文描述。
  result.[N].desc_en
    string    应用的英文描述。
  result.[N].database_type
    string    应用的数据库类型。
  result.[N].environment
    string    运行服务的环境标识。
  result.[N].owners.[N]
    array<string>    应用责任人。
  result.[N].app_type
    string    App类型。
  result.[N].permission_control
    string    App权限控制。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_num": 1,
  "page_size": 15,
  "result": [
    {
      "app_type": "default",
      "create_by": "",
      "create_time": 1673474220000,
      "database_type": "",
      "desc_cn": "",
      "desc_en": "",
      "environment": "",
      "id": "",
      "mark_for_delete": 0,
      "name_cn": "",
      "name_en": "",
      "owners": [
        "op_svc_idme_container1",
        "dme-console"
      ],
      "permission_control": "NONE",
      "project_id": "",
      "update_by": "",
      "update_time": 1682984766000
    }
  ],
  "total_pages": 1,
  "total_size": 13
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
