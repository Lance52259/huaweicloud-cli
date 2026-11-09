# DeleteService

删除已注册服务

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`DELETE /v1/services/{{service_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    integer    path    注册服务唯一标识，该值由注册接口返回
```

## 请求示例

```bash
hcloud Cloudtest DeleteService --cli-profile=profileName --service_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 204）字段：

```text
  error_code
    string    接口调用失败错误码
  error_msg
    string    接口调用失败错误信息
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
