# UpdateInstanceRoute

更新云模式域名路由信息

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/waf/instance/{{instance_id}}/route`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释：**
    域名Id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --[N].cname
    optional    string    body    WAF集群的cname后缀
  --[N].name
    optional    string    body    WAF集群名称
  --[N].servers.[N].address
    optional    string    body    客户端访问的源站服务器的IP地址
  --[N].servers.[N].back_protocol
    optional    string    body    **参数解释：**
    WAF转发客户端请求到防护域名源站服务器的协议
    **约束限制：**
    不涉及
    **取值范围：**
     - HTTP: HTTP协议
     - HTTPS: HTTPS协议
    
    **默认取值：**
    不涉及
  --[N].servers.[N].port
    optional    integer    body    WAF转发客户端请求到源站服务的业务端口
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF UpdateInstanceRoute --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdateInstanceRoute --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cname": "string",
    "name": "string",
    "servers": [
      {
        "address": "string",
        "back_protocol": "HTTP",
        "port": 0
      }
    ]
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
hcloud WAF UpdateInstanceRoute --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].cname
    string    WAF集群的cname后缀
  [N].name
    string    WAF集群名称
  [N].servers.[N].back_protocol
    string    **参数解释：**
    WAF转发客户端请求到防护域名源站服务器的协议
    **约束限制：**
    不涉及
    **取值范围：**
     - HTTP: HTTP协议
     - HTTPS: HTTPS协议
    
    **默认取值：**
    不涉及
  [N].servers.[N].address
    string    客户端访问的源站服务器的IP地址
  [N].servers.[N].port
    integer    WAF转发客户端请求到源站服务的业务端口
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "name": "Beijing",
    "servers": [
      {
        "address": "1.1.1.1",
        "back_protocol": "HTTP",
        "port": 80
      },
      {
        "address": "1.1.1.2",
        "back_protocol": "HTTP",
        "port": 80
      }
    ]
  },
  {
    "name": "Langfang",
    "servers": [
      {
        "address": "1.1.1.1",
        "back_protocol": "HTTP",
        "port": 80
      },
      {
        "address": "1.1.1.2",
        "back_protocol": "HTTP",
        "port": 80
      }
    ]
  },
  {
    "name": "Internal",
    "servers": [
      {
        "address": "1.1.1.1",
        "back_protocol": "HTTP",
        "port": 80
      },
      {
        "address": "1.1.1.2",
        "back_protocol": "HTTP",
        "port": 80
      }
    ]
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
