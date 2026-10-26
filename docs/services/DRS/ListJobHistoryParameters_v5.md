# ListJobHistoryParameters

查询任务的参数配置修改历史
- 仅engine_type为mysql、mysql-to-pgl、mysql-to-gaussdbv5、mysql-to-gaussdbv5ha、mysql-to-dws、mysql-to-taurus、mysql-to-kafka、mysql-to-elasticsearch、mysql-to-oracle且任务状态只能为配置中、全量中、增量中、全量失败、增量失败、暂停中的实时同步任务支持。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/configuration-histories`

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
    required    string    path    任务ID。
  --begin_time
    optional    string    query    开始时间，格式为毫秒级时间戳。
  --end_time
    optional    string    query    结束时间，格式为毫秒级时间戳。
  --limit
    optional    integer    query    每页显示的条目数量。默认为10，取值范围【1-1000】
  --name
    optional    string    query    参数名称。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset 大于等于 0。默认为0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS ListJobHistoryParameters/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListJobHistoryParameters/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "end_time": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS ListJobHistoryParameters/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    历史记录总数。
  parameter_history_config_list.[N].name
    string    参数名称。
  parameter_history_config_list.[N].old_value
    string    旧参数值。
  parameter_history_config_list.[N].new_value
    string    新参数值。
  parameter_history_config_list.[N].is_update_success
    boolean    更新结果。true：成功，false：失败
  parameter_history_config_list.[N].is_applied
    boolean    是否已应用。true：已应用，false：未应用
  parameter_history_config_list.[N].update_time
    string    参数修改时间。
  parameter_history_config_list.[N].apply_time
    string    参数应用时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "parameter_history_config_list": [
    {
      "apply_time": "2020-09-01T18:50:20Z",
      "is_applied": "true",
      "is_update_success": true,
      "name": "strapplier_thread_numing",
      "new_value": "20",
      "old_value": "10",
      "update_time": "2020-09-01T18:50:20Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
