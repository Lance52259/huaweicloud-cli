# ShowAutoScalingHistory

查询自动变配历史记录.

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/auto-scaling/history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --limit
    optional    string    query    查询记录数。默认为20。
  --offset
    optional    string    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowAutoScalingHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowAutoScalingHistory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud GaussDB ShowAutoScalingHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    记录总数。
  records.[N].id
    string    记录ID。
  records.[N].instance_id
    string    实例ID。
  records.[N].instance_name
    string    实例名称。
  records.[N].scaling_type
    string    变配类型。
  records.[N].original_value
    string    原始值。
  records.[N].target_value
    string    目标值。
  records.[N].result
    string    变配结果。
  records.[N].create_at
    string    变配时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "create_at": "2023-04-30T16:47:40.877Z",
      "id": "2f5f3eeb-16c7-4b0c-bd44-4b2968275abe",
      "instance_id": "94bb6ce031424d02a1c61019d1d2298bin07",
      "instance_name": "gaussdbformysql-ins01",
      "original_value": "gaussdb.mysql.medium.x86.4",
      "result": "SUCCESSFUL",
      "scaling_type": "ENLARGE_FLAVOR",
      "target_value": "gaussdb.mysql.large.x86.4"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
