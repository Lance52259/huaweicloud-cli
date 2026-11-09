# OperateScriptJob

操作类型：取消实例、跳过批次、取消整个工单、暂停整个工单、继续整个工单

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`PUT /v1/job/script/orders/{{execute_uuid}}/operation`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    国际化标记，zh-cn表示中文，en-us或不传表示英文
  --x-project-id
    optional    string    header    项目ID，一个项目对应一个region
  --x-user-profile
    optional    string    header    IAM5.0用户信息
  --execute_uuid
    required    string    path    脚本工单的执行Id，取自executeJobScript和ListJobScriptOrders返回体中
  --operation_type
    required    string    body    操作类型：取消实例、跳过批次、取消整个工单、暂停整个工单、继续整个工单
    CANCEL_INSTANCE：取消实例
    SKIP_BATCH：跳过批次
    CANCEL_ORDER：取消整个工单
    PAUSE_ORDER：暂停整个工单
    CONTINUE_ORDER：继续整个工单
  --batch_index
    optional    integer    body    适用于批次操作时
  --instance_id
    optional    integer    body    适用于实例操作时
    非script_execute_instance_do中iD，需要新增字段
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC OperateScriptJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC OperateScriptJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "batch_index": 1,
    "instance_id": 9223,
    "operation_type": "CANCEL_INSTANCE"
  },
  "path": {
    "execute_uuid": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC OperateScriptJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    操作的工单execute_uuid
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "SCT2023121119543302aa91a06"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
