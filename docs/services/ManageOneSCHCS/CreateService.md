# CreateService

新增service

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"name": "vpc","context_path": "/vpc"}" -X POST "https://{endpoint}/silvan/rest/v1.0/services"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /silvan/rest/v1.0/services`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --context_path
    required    string    body    服务UI包中发请求时，给uri添加的前缀，由不带<、>的字符组成，长度范围0~255
  --name
    required    string    body    服务名称,由不带<、>的字符组成，长度范围1~255
  --port
    required    integer    body    服务对外端口。
  --connect_timeout
    optional    integer    body    与上游服务建立连接的时间(毫秒)。默认为60000。
  --host
    optional    string    body    上游服务的地址。
  --path
    optional    string    body    服务路径，由不带<、>的字符组成，长度范围0~1024
  --protocol
    optional    string    body    服务支持的协议类型，可以是http或https，默认为https。
  --read_timeout
    optional    integer    body    将请求发送到上游服务器的两个连续读操作之间的超时时间(毫秒)。默认为60000。
  --retries
    optional    integer    body    代理失败后重试执行的次数。默认为3并且不能大于5。
  --write_timeout
    optional    integer    body    将请求发送到上游服务的两个连续写操作之间的超时时间(毫秒)。默认为60000。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateService --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateService --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "connect_timeout": 1,
    "context_path": "value",
    "host": "value",
    "name": "value",
    "path": "value",
    "port": 1,
    "protocol": "value",
    "read_timeout": 1,
    "retries": 1,
    "write_timeout": 1
  }
}
```

```bash
hcloud ManageOneSCHCS CreateService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "31faf634-6ba0-440d-b07a-13ba4cb79205"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
