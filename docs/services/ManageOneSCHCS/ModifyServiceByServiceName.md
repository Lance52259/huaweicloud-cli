# ModifyServiceByServiceName

修改服务信息

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"name": "aaa","protocol": null,"host": null,"port": 0,"retries": 0,"path": null,"contextPath": "aaa","connectTimeout": 0,"writeTimeout": 0,"readTimeout": 0}" -X PATCH "https://{endpoint}/silvan/rest/v1.0/services/vpn"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PATCH /silvan/rest/v1.0/services/{{service_name}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_name
    required    string    path    服务名称。
  --context_path
    required    string    body    服务UI包中发请求时，给uri添加的前缀，由不带<、>的字符组成，长度范围0~255
  --host
    required    string    body    服务主机。
  --path
    required    string    body    服务路径，由不带<、>的字符组成，长度范围0~1024
  --port
    required    integer    body    服务对外端口。
  --protocol
    required    string    body    服务支持的协议类型，可以是http或https，默认为https。
  --retries
    required    integer    body    代理失败后重试执行的次数。默认为3并且不能大于5。
  --connect_timeout
    optional    integer    body    与上游服务建立连接的时间(毫秒)。默认为60000。
  --read_timeout
    optional    integer    body    将请求发送到上游服务器的两个连续读操作之间的超时时间(毫秒)。默认为60000。
  --write_timeout
    optional    integer    body    将请求发送到上游服务的两个连续写操作之间的超时时间(毫秒)。默认为60000。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ModifyServiceByServiceName --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyServiceByServiceName --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "connect_timeout": 1,
    "context_path": "value",
    "host": "value",
    "path": "value",
    "port": 1,
    "protocol": "value",
    "read_timeout": 1,
    "retries": 1,
    "write_timeout": 1
  },
  "path": {
    "service_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ModifyServiceByServiceName --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "31faf634-6ba0-440d-b07a-13ba4cb79205"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
