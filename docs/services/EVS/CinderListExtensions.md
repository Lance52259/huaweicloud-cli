# CinderListExtensions

查询扩展接口。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/extensions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud EVS CinderListExtensions --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  extensions.[N].alias
    string    扩展的别名。
  extensions.[N].description
    string    描述
  extensions.[N].links.[N].href
    string    对应的快捷链接。
  extensions.[N].links.[N].rel
    string    快捷链接标记名称。
  extensions.[N].name
    string    云硬盘传递的名称。
  extensions.[N].updated
    string    最后的更新时间。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.+XX.XX，其中+XX.XX表示时区。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "extensions": [
    {
      "alias": "OS-SCH-HNT",
      "description": "Pass arbitrary key/value pairs to the scheduler.",
      "links": [],
      "name": "SchedulerHints",
      "updated": "2013-04-18T00:00:00+00:00"
    },
    {
      "alias": "os-hosts",
      "description": "Admin-only host administration.",
      "links": [],
      "name": "Hosts",
      "updated": "2011-06-29T00:00:00+00:00"
    },
    {
      "alias": "os-vol-tenant-attr",
      "description": "Expose the internal project_id as an attribute of a volume.",
      "links": [],
      "name": "VolumeTenantAttribute",
      "updated": "2011-11-03T00:00:00+00:00"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
