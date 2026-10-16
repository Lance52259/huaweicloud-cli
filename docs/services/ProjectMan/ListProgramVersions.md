# ListProgramVersions

查询项目空间的版本列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/programs/{{program_id}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --program_id
    required    string    path    项目空间id
  --include_deleted
    optional    boolean    query    是否包含被删除的版本,true 查询中包含已经删除的版本
  --limit
    optional    integer    query    查询项目空间版本列表数目，最大为100
  --offset
    optional    integer    query    查询项目空间版本列表偏移量
  --program_version_name
    optional    string    query    模糊查询项目空间版本名称
  --status_id
    optional    integer    query    版本状态id
```

## 请求示例

1. 执行 `hcloud ProjectMan ListProgramVersions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListProgramVersions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "program_id": "value"
  },
  "query": {
    "include_deleted": true,
    "limit": 1,
    "offset": 1,
    "program_version_name": "value",
    "status_id": 1
  }
}
```

```bash
hcloud ProjectMan ListProgramVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  program_versions.[N].program_id
    string    项目空间id
  program_versions.[N].program_version_id
    string    空间版本id
  program_versions.[N].program_version_name
    string    版本名称
  program_versions.[N].created_time
    integer    版本创建时间,长整型时间戳
  program_versions.[N].updated_time
    integer    版本更新时间,长整型时间戳
  program_versions.[N].end_time
    integer    版本开始时间,长整型时间戳
  program_versions.[N].begin_time
    integer    版本结束时间,长整型时间戳
  program_versions.[N].description
    string    版本描述
  program_versions.[N].done_ratio
    string    版本完成度
  program_versions.[N].creator.user_id
    string    用户uuid
  program_versions.[N].creator.user_name
    string    用户名
  program_versions.[N].creator.nick_name
    string    昵称
  program_versions.[N].creator.domain_id
    string    租户uuid
  program_versions.[N].creator.domain_name
    string    租户名
  program_versions.[N].status.id
    string    状态id
  program_versions.[N].status.name
    string    状态id对应的值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "program_versions": [
    {
      "begin_time": 1639238400000,
      "created_time": 123456789,
      "creator": {
        "domain_id": "9b33eb1d219140fea54d3b5ac689b073",
        "domain_name": "devcloud_test",
        "nick_name": "红海",
        "user_id": "0a938608ac00f2271f2ec01cccb94c19",
        "user_name": "Banna"
      },
      "description": "创建版本样例",
      "done_ratio": "20%",
      "end_time": 1639238400000,
      "program_id": "8a8220f4e57d41bc99b2def1cf00e15b",
      "program_version_id": "cd359c38bf324c36ac7304b46307f442",
      "program_version_name": "创建版本样例",
      "status": "string",
      "updated_time": 23456799
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
