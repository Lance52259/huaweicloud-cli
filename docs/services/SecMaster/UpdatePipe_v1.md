# UpdatePipe

修改数据管道

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes/{{pipe_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pipe_id
    required    string    path    管道ID
  --workspace_id
    required    string    path    工作空间ID
  --description
    optional    string    body    描述
  --shards
    optional    integer    body    分区个数；默认创建1个，最大支持创建10个分区
  --storage_period
    optional    integer    body    数据的保存时间，单位为天；默认30天，取值范围为1~3600
```

## 请求示例

1. 执行 `hcloud SecMaster UpdatePipe/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdatePipe/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "shards": 1,
    "storage_period": 1
  },
  "path": {
    "pipe_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdatePipe/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_by
    string    创建者
  create_time
    integer    创建时间
  dataspace_id
    string    数据空间ID
  dataspace_name
    string    数据空间名称
  description
    string    描述
  domain_id
    string    账号ID
  pipe_id
    string    数据管道ID
  pipe_name
    string    数据管道名称
  pipe_type
    string    数据管道类型；可选值：system-defined(系统预定义)、user-defined(用户自定义)
  project_id
    string    项目ID
  shards
    integer    分区个数；默认创建1个，最大支持创建64个分区
  storage_period
    integer    数据的保存时间，单位为天；默认30天，取值范围为1~3600
  update_by
    string    更新者
  update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_by": "0642ed520xxxxxxebedb6e57xxxxxxxx",
  "create_time": 1584883694354,
  "dataspace_id": "a00106ba-bede-453c-8488-b60c70bd6aed",
  "dataspace_name": "dataspace-01",
  "description": "test pipe",
  "domain_id": "0531ed520xxxxxxebedb6e57xxxxxxxx",
  "pipe_id": "b22106ba-bede-453c-8488-b60c70bd6aed",
  "pipe_name": "pipe-01",
  "pipe_type": "system-defined",
  "project_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
  "shards": 3,
  "storage_period": 30,
  "update_by": "0642ed520xxxxxxebedb6e57xxxxxxxx",
  "update_time": 1584883694354
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
