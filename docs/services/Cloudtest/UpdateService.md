# UpdateService

更新已注册服务

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`PUT /v1/services/{{service_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    integer    path    注册服务唯一标识，该值由注册接口返回
  --server_host
    required    string    body    server_host是由用户提供的域名。 我们会通过此域名进行接口调用，请以https/http开头,长度小于等于128位字符。 TestHub将会通过此域名下的接口，保证服务数据与用户系统数据的一致性。
  --service_name
    required    string    body    测试类型名称，用于界面显示，不能使用当前保留名，长度小于等于16位字符
```

## 请求示例

```bash
hcloud Cloudtest UpdateService --cli-profile=profileName --service_id=1 --server_host=value --service_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_name
    string    接口调用成功返回的服务名
  service_id
    integer    接口调用成功返回的服务id
  error_code
    string    接口调用成功不返回，调用失败错误码
  error_msg
    string    接口调用成功不返回，调用失败错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "CLOUDTEST.00XXXXXX",
  "error_msg": "返回的错误信息",
  "service_id": 13,
  "service_name": "某个新服务名称"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
