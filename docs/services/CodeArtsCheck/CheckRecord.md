# CheckRecord

提供每次扫描的问题数量统计

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tasks/{{task_id}}/checkrecord`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsCheck CheckRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck CheckRecord --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsCheck CheckRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    array    **参数解释：**
    每次扫描的各个问题级别的问题数量。
  data.check_end_time
    string    **参数解释：**
    检查任务执行结束时间，使用UTC时间，格式为yyyy-MM-ddTHH:mm:ssZ。例如：2020-09-25T12:05:00Z。
    **取值范围：**
    不涉及。
  data.check_time
    string    **参数解释：**
    检查任务执行开始时间，使用UTC时间，格式为yyyy-MM-ddTHH:mm:ssZ。例如：2020-09-25T12:05:00Z。
    **取值范围：**
    不涉及。
  data.issue_counts
    string    **参数解释：**
    各个问题级别的问题数量。
  data.issue_counts.critical
    integer    **参数解释：**
    致命问题数量。不包括已忽略和已修复问题。
    **取值范围：**
    不涉及。
  data.issue_counts.normal
    integer    **参数解释：**
    一般问题数量。不包括已忽略和已修复问题。
    **取值范围：**
    不涉及。
  data.issue_counts.prompt
    integer    **参数解释：**
    提示问题数量。不包括已忽略和已修复问题。
    **取值范围：**
    不涉及。
  data.issue_counts.serious
    integer    **参数解释：**
    严重问题数量。不包括已忽略和已修复问题。
    **取值范围：**
    不涉及。
  total
    integer    **参数解释：**
    扫描次数总数。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "check_end_time": "2020-02-10T11:38:46Z",
      "check_time": "2020-02-10T11:31:46Z",
      "issue_counts": {
        "critical": 0,
        "normal": 2,
        "prompt": 3,
        "serious": 1
      }
    }
  ],
  "total": 2
}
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
