# ListTemplates

查询批量创建模板列表。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --limit
    optional    integer    query    查询返回记录的数量限制。
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录。
```

## 请求示例

```bash
hcloud DRS ListTemplates/v5 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  export_report_obs_files.[N].file_name
    string    文件名称。
  export_report_obs_files.[N].last_modified
    string    最后修改时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "export_report_obs_files": [
    {
      "file_name": "2e69ebb1-f06d-4eb2-a789-2883629jb204_postgresql_20250703094510.xlsx",
      "last_modified": "2025-07-03T09:44:12Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
