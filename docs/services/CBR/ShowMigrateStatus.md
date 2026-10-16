# ShowMigrateStatus

查询迁移结果

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`GET /v3/migrates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --all_regions
    optional    boolean    query    是否查询其他区域结果
```

## 请求示例

```bash
hcloud CBR ShowMigrateStatus --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    租户迁移状态
  project_status.[N].status
    string    迁移状态
  project_status.[N].project_id
    string    项目ID
  project_status.[N].project_name
    string    项目名称
  project_status.[N].region_id
    string    区域ID
  project_status.[N].progress
    integer    迁移进度
  project_status.[N].fail_code
    integer    失败错误码（仅当项目状态为失败时才有该参数）。
  project_status.[N].fail_reason
    string    失败原因（仅当项目状态为失败时才有该参数）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "project_status": [
    {
      "fail_code": 4002,
      "fail_reason": "An error occurred when converting models: dictionary keys changed during iteration.",
      "progress": 1,
      "project_id": "fe1431a61f4242dd87e548f8f42ec0b4",
      "project_name": "cn-north-7",
      "region_id": "cn-north-7",
      "status": "failed"
    },
    {
      "progress": 100,
      "project_id": "bccd81411c254e6890fe88d2f2ce406b",
      "project_name": "cn-north-7-virtual",
      "region_id": "cn-north-7",
      "status": "success"
    }
  ],
  "status": "failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
