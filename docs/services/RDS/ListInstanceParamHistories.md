# ListInstanceParamHistories

实例参数修改历史。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/configuration-histories`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --end_time
    optional    string    query    结束时间 默认为当前时间 格式如 2020-09-01T18:50:20Z
  --limit
    optional    integer    query    分页参数
  --offset
    optional    integer    query    分页参数
  --param_name
    optional    string    query    参数名称
  --start_time
    optional    string    query    开始时间 默认为当前时间的前7天 格式如 2020-09-01T18:50:20Z
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListInstanceParamHistories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListInstanceParamHistories --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "param_name": "value",
    "start_time": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ListInstanceParamHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "histories": [
    {
      "applied": true,
      "apply_time": "2022-10-31T01:46:29+0000",
      "new_value": "2",
      "old_value": "0",
      "parameter_name": "fill factor (%)",
      "update_result": "SUCCESS",
      "update_time": "2022-10-29T09:39:21+0000"
    },
    {
      "applied": true,
      "apply_time": "2022-10-29T09:38:36+0000",
      "new_value": "20",
      "old_value": "10",
      "parameter_name": "remote login timeout (s)",
      "update_result": "SUCCESS",
      "update_time": "2022-10-29T09:38:36+0000"
    },
    {
      "applied": true,
      "apply_time": "2022-10-29T09:40:30+0000",
      "new_value": "601",
      "old_value": "600",
      "parameter_name": "remote query timeout (s)",
      "update_result": "SUCCESS",
      "update_time": "2022-10-29T09:40:30+0000"
    }
  ],
  "total_count": 3
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
