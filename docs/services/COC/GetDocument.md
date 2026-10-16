# GetDocument

查询自定义作业详情。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/documents/{{document_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --document_id
    required    string    path    作业uuid
  --document_type
    optional    string    query    执行的作业类型
    枚举：PUBLIC/PRIVATE
    默认PRIVATE
  --version
    optional    string    query    作业版本号，示例值v1、v2，不传默认查询最新版本
```

## 请求示例

```bash
hcloud COC GetDocument --cli-profile=profileName --document_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误信息
  data.id
    string    作业id
  data.document_id
    string    作业uuid
  data.name
    string    作业名称
  data.content
    string    作业内容，DSL语句
  data.create_time
    integer    创建时间
  data.update_time
    integer    更新时间
  data.version
    string    作业版本，如v1
  data.creator
    string    创建人
  data.modifier
    string    修改人
  data.enterprise_project_id
    string    企业项目id
  data.versions.[N].version
    string    版本号，如v1
  data.versions.[N].version_uuid
    string    版本id
  data.versions.[N].create_time
    string    版本创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "content": "meta:\n  name: test_document\n  schemaVersion: 3\n  description: \"\"\ninputs: {}\nsteps:\n  - name: pause\n    description: pause\n    task: hwc:runbook:suspend@1.0.0\n    inputs: {}\n    outputs: []",
    "create_time": 1751364159273,
    "creator": "COC-xxxxx",
    "description": "",
    "document_id": "DM2025070118023xxxxxxxxxx",
    "enterprise_project_id": "0",
    "id": 123,
    "modifier": "COC-xxxx",
    "name": "test_document",
    "risk_level": "LOW",
    "update_time": 1751374833988,
    "version": "v2",
    "versions": [
      {
        "create_time": 1751374833988,
        "version": "v2",
        "version_uuid": "573634e7-5e69-4b4b-b4a1-b74xxxx"
      },
      {
        "create_time": 1751364159273,
        "version": "v1",
        "version_uuid": "4530982f-f60b-479e-8145-b6d3xxxx"
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
