# ChangeAgentStatus

改变指定实例的采集状态：开启和关闭。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/apm-service/agent-mgr/change-status`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-business-id
    required    integer    header    应用id。
  --instance_list.[N]
    required    array<integer>    body    探针实例id列表。
  --region
    required    string    body    探针所在的区域。
  --target_status
    required    integer    body    期望探针改变后的状态，0或1，0表示启用，1表示停用。
  --env_id
    optional    integer    body    探针所属环境的id。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APM ChangeAgentStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM ChangeAgentStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "env_id": 0,
    "instance_list": [
      {}
    ],
    "region": "string",
    "target_status": 0
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APM ChangeAgentStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flag
    string    返回结果ok表示成功。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"\t\nResponse body\nDownload\n{\n  \"flag\": \"ok\"\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
