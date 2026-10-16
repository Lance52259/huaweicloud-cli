# BatchShowPhoneConnectInfos

获取云手机连接信息。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-phone/phones/batch-connection`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --client_type
    required    string    body    申请接入的客户端类型
    - ANDROID: 安卓平台SDK
    - WINDOWS: Windows平台SDK
    - H5_MOBILE: H5移动端SDK
    - H5_PC: H5 PC端SDK
    - IOS: iOS平台SDK
  --phone_ids.[N]
    required    array<string>    body    phone_id数组，单次请求最大限制10
```

## 请求示例

1. 执行 `hcloud CPH BatchShowPhoneConnectInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH BatchShowPhoneConnectInfos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "client_type": "value",
    "phone_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPH BatchShowPhoneConnectInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  connect_infos.[N].phone_id
    string    云手机的唯一标识。
  connect_infos.[N].access_info.access_ip
    string    云手机实例的公网访问IP
  connect_infos.[N].access_info.intranet_ip
    string    云手机实例的内网访问IP
  connect_infos.[N].access_info.access_ipv6
    string    云手机服务器IPv6 IP
  connect_infos.[N].access_info.access_port
    integer    云手机实例的访问端口
  connect_infos.[N].access_info.session_id
    string    本次接入的会话ID
  connect_infos.[N].access_info.timestamp
    string    时间戳
  connect_infos.[N].access_info.ticket
    string    签名令牌
  errors.[N].phone_id
    string    云手机的唯一标识ID。
  errors.[N].error_code
    string    错误码。
  errors.[N].error_msg
    string    错误说明。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connect_infos": [
    {
      "access_info": {
        "access_ip": "213.32.43.22",
        "access_ipv6": "2001:db8:a583:b62:e5ea:4a6b:de7b:f97d",
        "access_port": 14308,
        "intranet_ip": "192.168.0.25",
        "session_id": "9864567a7bab40f34711234cb8087474",
        "ticket": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
        "timestamp": "122478329742"
      },
      "phone_id": "1564567b8bab40f34711234cb80d8574"
    }
  ],
  "errors": [
    {
      "error_code": "CPS.0018",
      "error_msg": "Access info not found.",
      "phone_id": "1234567b8bab40ffb711234cb80d0234"
    },
    {
      "error_code": "CPS.0005",
      "error_msg": "Phone not found.",
      "phone_id": "1234567b8bab40ffb711234cb8654321"
    }
  ],
  "request_id": "70bb40bef50e4a14b116a5a527fd7432"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
