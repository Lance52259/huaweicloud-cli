# ListPipes

获取数据管道列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --dataspace_id
    optional    string    query    数据空间ID
  --limit
    optional    integer    query    每页数量
  --offset
    optional    integer    query    第几页
  --pipe_id
    optional    string    query    管道ID
  --pipe_name
    optional    string    query    pipe name
  --pipe_type
    optional    string    query    数据管道类型；可选值：system-defined(系统预定义)、user-defined(用户自定义)
  --sort_dir
    optional    string    query    排序顺序
  --sort_key
    optional    string    query    排序字段
```

## 请求示例

1. 执行 `hcloud SecMaster ListPipes/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListPipes/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "dataspace_id": "value",
    "limit": 1,
    "offset": 1,
    "pipe_id": "value",
    "pipe_name": "value",
    "pipe_type": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud SecMaster ListPipes/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数量
  records.[N].create_by
    string    创建者
  records.[N].create_time
    integer    创建时间
  records.[N].dataspace_id
    string    数据空间ID
  records.[N].dataspace_name
    string    数据空间名称
  records.[N].description
    string    描述
  records.[N].domain_id
    string    账号ID
  records.[N].pipe_id
    string    数据管道ID
  records.[N].pipe_name
    string    数据管道名称
  records.[N].pipe_type
    string    数据管道类型；可选值：system-defined(系统预定义)、user-defined(用户自定义)
  records.[N].project_id
    string    项目ID
  records.[N].shards
    integer    分区个数；默认创建1个，最大支持创建64个分区
  records.[N].storage_period
    integer    数据的保存时间，单位为天；默认30天，取值范围为1~3600
  records.[N].update_by
    string    更新者
  records.[N].update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "records": [
    {
      "create_by": "test_user",
      "create_time": 1754998254580,
      "description": "test123",
      "pipe_id": "7bdb801d-a761-451e-97bb-5c1d172ee442",
      "pipe_name": "cp1_0812",
      "project_id": "c796dfc5f1644915ae072b7642a2cd93",
      "update_by": "test_user",
      "update_time": 1768383768886
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
