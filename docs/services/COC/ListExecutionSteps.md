# ListExecutionSteps

查询工单步骤详情。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/executions/{{execution_id}}/steps`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --execution_id
    required    string    path    -
  --execution_step_id_list
    optional    array<string>    query    步骤id数组
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    从offset指定的下一条数据开始查询
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC ListExecutionSteps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListExecutionSteps --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "execution_id": "value"
  },
  "query": {
    "execution_step_id_list": [
      "value1"
    ],
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC ListExecutionSteps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误信息
  data.[N].execution_step_id
    string    工单步骤id
  data.[N].action
    string    原子能力action
  data.[N].start_time
    integer    工单步骤开始时间
  data.[N].end_time
    integer    工单步骤结束时间
  data.[N].message
    string    工单步骤执行信息
  data.[N].name
    string    工单步骤名称
  data.[N].status
    string    工单步骤执行状态
  data.[N].inputs.[N].key
    string    参数的key
  data.[N].inputs.[N].value
    string    参数的value
  data.[N].outputs.[N].key
    string    参数的key
  data.[N].outputs.[N].value
    string    参数的value
  data.[N].properties.{*}
    string    工单步骤附加属性，map形式存储，如展示内网ip，则为{"fixed_ip": "192.168.1.228"}
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "action": "string",
      "end_time": 0,
      "execution_step_id": "string",
      "inputs": [
        "string"
      ],
      "message": "string",
      "name": "string",
      "outputs": [
        "string"
      ],
      "properties": {
        "{*}": "string"
      },
      "start_time": 0,
      "status": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string",
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
