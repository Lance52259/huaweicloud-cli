# CreateReport

保存单个自定义报表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /GT3KServer/v4/{{project_id}}/versions/{{version_id}}/custom-reports`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --version_id
    required    string    path    版本uri
  --analysis_dim_row
    optional    string    body    分析维度
  --compare_dim_column
    optional    string    body    对比维度
  --filter.creatorIds
    optional    string    body    创建人
  --filter.endTime
    optional    string    body    结束时间
  --filter.isAssociateIssue
    optional    string    body    是否关联需求
  --filter.labelIds
    optional    string    body    标签
  --filter.moduleIds
    optional    string    body    级别
  --filter.ownerIds
    optional    string    body    所属人
  --filter.ranks
    optional    string    body    级别
  --filter.releaseIds
    optional    string    body    releaseId
  --filter.results
    optional    string    body    结果
  --filter.startTime
    optional    string    body    开始时间
  --filter.status
    optional    string    body    状态
  --name
    optional    string    body    报表名称
  --type
    optional    integer    body    报表类型 1：首页用例库， 2：质量报告
  --workpiece_type
    optional    string    body    工件类型(用例：case,测试套：suite)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest CreateReport --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest CreateReport --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "analysis_dim_row": "name",
    "compare_dim_column": "name",
    "filter": {
      "creatorIds": "1445148",
      "endTime": "2020-09-08 10:42:07",
      "isAssociateIssue": "true",
      "labelIds": "1",
      "moduleIds": "1",
      "ownerIds": "1445148",
      "ranks": "1",
      "releaseIds": "1",
      "results": "1",
      "startTime": "2020-09-08 10:42:07",
      "status": "1"
    },
    "name": "name",
    "type": 0,
    "workpiece_type": "case"
  },
  "path": {
    "project_id": "value",
    "version_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest CreateReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    success|error
  result.value
    string    -
  error.code
    string    业务失败的错误码
  error.reason
    string    业务失败的提示内容
  request_id
    string    由接口调用方传入，建议使用UUID保证请求的唯一性。
  server_address
    string    对内接口才有此属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "value": "string"
  },
  "server_address": "string",
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "reason": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
