# ListAllInstanceRepositories

获取当前项目下所有企业仓库实例的仓库列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/repositories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    条目数量，用于分页查询，默认值为100，最大值为100
  --marker
    optional    string    query    分页查询时的查询标记，使用上一次接口调用返回的next_marker值，默认值从第一条数据查询。**注意：marker和limit参数需要配套使用。**
  --name
    optional    string    query    仓库名称
```

## 请求示例

```bash
hcloud SWR ListAllInstanceRepositories --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info.next_marker
    string    下一次分页查询的起始标记。如果未返回该值，则表示数据已查询完毕
  repositories.[N]
    array<string>    仓库列表详情
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "repositories": [
    {
      "artifact_count": 12,
      "created_at": "2020-09-19T01:39:58.326Z",
      "description": "test",
      "id": 158,
      "instance_id": "xx-xx-xx-xx",
      "instance_name": "test",
      "name": "ccccc/test",
      "namespace_id": 36,
      "pull_count": 12,
      "tag_count": 1,
      "updated_at": "2020-10-27T07:28:04.051Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
