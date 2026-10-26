# ListDiagnosisTasks

查询诊断记录。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/diagnosis/tasks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --creator
    optional    string    query    诊断工单创建者
  --end_time
    optional    integer    query    诊断工单的执行结束时间
  --limit
    optional    integer    query    分页查询页大小
  --offset
    optional    integer    query    分页查询页索引
  --page_index
    optional    integer    query    分页查询页索引
  --page_size
    optional    integer    query    分页查询页大小
  --region
    optional    string    query    被诊断实例所在区域
  --start_time
    optional    integer    query    诊断工单的开始执行时间
  --status
    optional    string    query    诊断任务执行状态
  --task_id
    optional    string    query    诊断任务工单ID
  --type
    optional    string    query    诊断任务实例类别
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC ListDiagnosisTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListDiagnosisTasks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "creator": "value",
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "page_index": 1,
    "page_size": 1,
    "region": "value",
    "start_time": 1,
    "status": "value",
    "task_id": "value",
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC ListDiagnosisTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    error_code
  error_msg
    string    error_msg
  data.total
    integer    一共有多少条数据
  data.data.[N]
    array<string>    诊断记录对象
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "data": [
      {
        "code": "string",
        "domain_id": "string",
        "end_time": "string",
        "id": "string",
        "instance_id": "string",
        "instance_name": "string",
        "instance_num": 0,
        "os_type": "string",
        "progress": 0,
        "project_id": "string",
        "region": "string",
        "start_time": "string",
        "status": "string",
        "type": "string",
        "user_id": "string",
        "user_name": "string",
        "work_order_id": "string"
      }
    ],
    "total": 0
  },
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
