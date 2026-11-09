# CollectDataFilterRules

采集数据过滤规则信息

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/jobs/{{job_id}}/filter-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    数据迁移任务ID，用于指定要查询过滤规则的目标任务。
  --filter_type
    required    string    body    数据过滤类型，取值分别是common、config。common表示简单条件过滤， config表示关联表过滤
  --is_all_rules
    optional    boolean    body    标记是否查询全部过滤规则（含已同步和未下发的），即 true（查询所有）、false（仅查询已同步）
  --limit
    optional    integer    body    查询返回记录的数量限制。
  --offset
    optional    integer    body    偏移量，表示查询该偏移量后面的记录。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS CollectDataFilterRules/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS CollectDataFilterRules/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "filter_type": "common,config",
    "is_all_rules": "true,false",
    "limit": 0,
    "offset": 0
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS CollectDataFilterRules/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    异步查询数据过滤规则的任务ID。需使用此ID轮询获取数据校验规则结果，参考接口/v5/{project_id}/jobs/{job_id}/filter-rules/result。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "id": "0eacda0b-9422-4535-8b62-537d1833638b"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
