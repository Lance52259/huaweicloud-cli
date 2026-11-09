# CreateRetryTranscodeTask

重试转码任务(仅供内部调用)。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/transcodings/task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --create_time
    optional    string    body    需重试任务起始时间，yyyymmddHHMMss。
  --end_time
    optional    string    body    需重试转码结束时间，yyyymmddHHMMss。
  --task_id
    optional    string    body    重试任务Id。
  --task_type
    optional    string    body    重试任务类型。
  --tenant_id
    optional    string    body    需重试任务租户id。
  --use_new_backend
    optional    boolean    body    重试任务是否发往新架构。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MPC CreateRetryTranscodeTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateRetryTranscodeTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "create_time": "string",
    "end_time": "string",
    "task_id": "string",
    "task_type": "animate",
    "tenant_id": "string",
    "use_new_backend": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MPC CreateRetryTranscodeTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
