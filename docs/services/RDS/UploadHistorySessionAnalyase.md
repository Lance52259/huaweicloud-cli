# UploadHistorySessionAnalyase

上传历史会话分析

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/history-session-analyse-upload`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --instance_id
    required    string    path    实例ID
  --end_time
    required    integer    body    参数解释：
    结束时间。
    格式为UTC时间戳。
    取值范围：
    不涉及。
    默认取值：
    不涉及。
  --start_time
    required    integer    body    参数解释：
    开始时间。
    格式为UTC时间戳。
    取值范围：
    不涉及。
    默认取值：
    不涉及。
  --type
    required    string    body    类型。
    session    表示下载历史会话
    wait_event    表示下载历史等待事件
    top_sql    表示下载历史top sql
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS UploadHistorySessionAnalyase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS UploadHistorySessionAnalyase --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": 1,
    "start_time": 1,
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS UploadHistorySessionAnalyase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "3f1affd1-f05f-48c5-84e5-642d2b2c7285"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
