# ListSmallVersion

查询小版本号

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/datastores/{{database_name}}/small-version`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --database_name
    required    string    path    数据库引擎名。
    取值范围：
    支持的引擎如下，不区分大小写：
    PostgreSQL
  --version
    required    string    query    数据库版本号。（可输入小版本号）
  --limit
    optional    integer    query    参数解释：
    查询记录数。
    约束限制：不涉及。
    取值范围：默认为100，不能为负数，最小值为1，最大值为100。
    默认取值：100
  --offset
    optional    integer    query    参数解释：
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    约束限制：必须为数字，不能为负数。
    取值范围：大于等于0的整数。
    默认取值：0
```

## 请求示例

1. 执行 `hcloud RDS ListSmallVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListSmallVersion --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "database_name": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "version": "value"
  }
}
```

```bash
hcloud RDS ListSmallVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    参数解释：
    查询总个数。
  data_stores
    array    参数解释：
    数据库版本信息列表。
  data_stores.favored
    boolean    参数解释：
    是否优选版本。
  data_stores.id
    string    参数解释：
    数据库版本ID，该字段不会有重复。
  data_stores.name
    string    参数解释：
    数据库版本号。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "data_stores": [
    {
      "favored": true,
      "id": "string",
      "name": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
