# CheckRecord

提供每次扫描的问题数量统计

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tasks/{{task_id}}/checkrecord`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
  --end_time
    optional    string    query    过滤结束时间,根据任务检查开始时间过滤
  --limit
    optional    integer    query    每页显示的数量,每页最多显示1000条
  --offset
    optional    integer    query    分页索引，偏移量
  --start_time
    optional    string    query    过滤开始时间,根据任务检查开始时间过滤
```

## 请求示例

1. 执行 `hcloud CodeArtsCheck CheckRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck CheckRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud CodeArtsCheck CheckRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].check_time
    string    检查任务执行开始时间
  data.[N].check_end_time
    string    检查任务执行结束时间
  data.[N].issue_counts.critical
    integer    致命问题
  data.[N].issue_counts.serious
    integer    严重问题
  data.[N].issue_counts.normal
    integer    常规问题
  data.[N].issue_counts.prompt
    integer    提示问题
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
