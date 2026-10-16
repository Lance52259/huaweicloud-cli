# ListLakeFormationInstances

查询用户创建的实例列表信息。

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    required    string    query    企业项目id
  --in_recycle_bin
    required    boolean    query    是否查询回收站中的实例
  --limit
    required    integer    query    分页一页显示数
  --offset
    required    integer    query    分页查询时的偏移量
  --name
    optional    string    query    使用LakeFormation实例名进行检索
  --tags
    optional    string    query    标签条件列表
```

## 请求示例

1. 执行 `hcloud LakeFormation ListLakeFormationInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation ListLakeFormationInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "in_recycle_bin": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "tags": "value"
  }
}
```

```bash
hcloud LakeFormation ListLakeFormationInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].instance_id
    string    LakeFormation实例ID。
  instances.[N].name
    string    实例名称。
  instances.[N].description
    string    描述。
  instances.[N].enterprise_project_id
    string    企业项目ID。
  instances.[N].shared
    boolean    逻辑多租和物理多租的判断。false为物理多租；true为逻辑多租。
  instances.[N].default_instance
    boolean    是否为默认实例
  instances.[N].create_time
    string    实例创建时间戳
  instances.[N].update_time
    string    实例更新时间戳
  instances.[N].status
    string    实例状态,RESOURCE_PREPARATION-实例资源准备中,RUNNING-实例运行中,RESOURCE_RELEASE-实例资源释放中,DELETED-实例已释放,RESOURCE_PREPARATION_FAIL-实例资源准备失败,FROZEN_RELEASABLE-可恢复冻结,FROZEN_UNRELEASABLE-不可恢复冻结,RECOVERING-恢复中,DELETING-删除中,SCALING-扩容中,SCALE_FAIL-扩容失败
  instances.[N].in_recycle_bin
    boolean    是否在回收站
  total
    integer    LakeFormation实例总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "create_time": "2022-11-08T04:08:39.000+00:00",
      "description": "string",
      "enterprise_project_id": "0",
      "in_recycle_bin": false,
      "instance_id": "9c368079-6401-4886-991d-0b1bb11e3702",
      "name": "LakeFormation_instance",
      "shared": false,
      "status": "RUNNING",
      "update_time": "2022-11-08T04:08:40.000+00:00"
    },
    {
      "create_time": "2022-11-08T04:07:42.000+00:00",
      "description": "string",
      "enterprise_project_id": "0",
      "in_recycle_bin": false,
      "instance_id": "dec259f5-c7a8-413e-91b3-67d66c512680",
      "name": "LakeFormation_instance_test",
      "shared": false,
      "status": "RUNNING",
      "update_time": "2022-11-08T04:07:42.000+00:00"
    }
  ],
  "total": 2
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
