# DeletePolicyInstance

删除指定策略实例

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`DELETE /v1/policyinstances/{{policyinstanceid}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --policyinstanceid
    required    string    path    策略实例id
```

## 请求示例

```bash
hcloud UCS DeletePolicyInstance --cli-profile=profileName --policyinstanceid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobID
    string    任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobID": "c7678551-1f7e-4699-9ea1-3baa2d32f552"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
