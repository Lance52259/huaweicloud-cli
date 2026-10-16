# ListJobsByInstance

根据条件分页列举任务信息，支持按任务名称模糊查询，支持按最近执行状态过滤。

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/lf-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    LakeFormation实例ID。创建实例时自动生成。例如：2180518f-42b8-4947-b20b-adfc53981a25。
  --limit
    required    integer    query    分页一页显示数。默认值为10。最小值为1，最大值为1000。
  --offset
    required    integer    query    分页查询时的偏移量。默认值为0。最小值为0，最大值为1000。
  --type
    required    string    query    METADATA_MIGRATION：元数据迁移、
    PERMISSION_MIGRATION：数据权限迁移、
    METADATA_DISCOVERY：元数据发现。
  --name_pattern
    optional    string    query    任务名通配符，用于任务名的匹配。
  --status
    optional    string    query    CREATED：已创建、
    SUBMITTED：已提交、
    RUNNING：运行中、
    SUCCESS：成功、
    FAILED：失败、
    STOPPED：已停止、
    PARTIAL_SUCCESS：部分成功。
```

## 请求示例

1. 执行 `hcloud LakeFormation ListJobsByInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation ListJobsByInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name_pattern": "value",
    "offset": 1,
    "status": "value",
    "type": "value"
  }
}
```

```bash
hcloud LakeFormation ListJobsByInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    任务总数。
  jobs.[N].id
    string    任务Id。
  jobs.[N].name
    string    任务名称。
  jobs.[N].type
    string    任务类型：METADATA_MIGRATION：元数据迁移任务、PERMISSION_MIGRATION：数据权限迁移任务、METADATA_DISCOVERY：元数据发现任务。
  jobs.[N].create_time
    string    任务创建时间戳。
  jobs.[N].start_time
    string    上次任务执行时间戳。
  jobs.[N].status
    string    CREATED：已创建、
    SUBMITTED：已提交、
    RUNNING：运行中、
    SUCCESS：成功、
    FAILED：失败、
    STOPPED：已停止。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "create_time": "2023-05-27T10:04:35.743Z",
      "id": "03141229-84cd-4b1b-9733-dd124320c125",
      "name": "testjob",
      "start_time": "2023-05-27T10:04:35.743Z",
      "status": {
        "status": "SUCCESS"
      },
      "type": "METADATA_MIGRATION"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "error_code": null,
    "error_msg": null,
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": "403",
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
