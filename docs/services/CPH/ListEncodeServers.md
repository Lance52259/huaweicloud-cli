# ListEncodeServers

查询编码服务列表。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-phone/encode-servers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页返回的资源个数。取值范围：1~100（默认值为100），一般设置为10、20、50。
  --offset
    optional    integer    query    偏移量为一个大于等于0整数，表示查询该偏移量后面的所有的资源数，默认值为0。
  --server_id
    optional    string    query    云手机服务器的唯一标识。
  --status
    optional    integer    query    状态列表。
    - 1：运行中
    - 2：异常
    - 3：重启中
    - 4：冻结
    - 5：关机
    - 100、1014、0：创建中
  --type
    optional    integer    query    编码服务类型。
    - 0：服务器
    - 1：容器
```

## 请求示例

1. 执行 `hcloud CPH ListEncodeServers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH ListEncodeServers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "server_id": "value",
    "status": 1,
    "type": 1
  }
}
```

```bash
hcloud CPH ListEncodeServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  encode_servers.[N].encode_server_name
    string    编码服务的名称，不大于64个字节。
  encode_servers.[N].encode_server_id
    string    编码服务的唯一标识ID，不大于32个字节。
  encode_servers.[N].encode_server_ip
    string    编码服务IP地址。
  encode_servers.[N].server_id
    string    云手机服务器ID，不大于32个字节。
  encode_servers.[N].keypair_name
    string    编码服务登录密钥名称。
  encode_servers.[N].type
    integer    编码服务类型。
    - 0：服务器
    - 1：容器
  encode_servers.[N].status
    integer    编码服务状态。
    - 1：运行中
    - 2：异常
    - 3：重启中
    - 0、4、5：创建中
  encode_servers.[N].access_infos.[N].listen_port
    integer    编码服务监听端口。
  encode_servers.[N].access_infos.[N].access_ip
    string    编码服务访问的公网IP（过期）。
  encode_servers.[N].access_infos.[N].intranet_ip
    string    编码服务访问的内网IP（过期）。
  encode_servers.[N].access_infos.[N].public_ip
    string    编码服务访问的公网IP（新增）。
  encode_servers.[N].access_infos.[N].server_ip
    string    编码服务访问的内网IP（新增）。
  encode_servers.[N].access_infos.[N].access_port
    integer    编码服务公网的访问端口。
  encode_servers.[N].access_infos.[N].type
    string    编码服务的端口类型，取值如下：
    - adb：云手机的ADB端口
    - vnc：云手机的VNC端口
    - cph_app_server：云游戏客户端接入端
    - cph_h5_server：云游戏H5 web网页接入端口
    - 其他值：用户自定义端口
  encode_servers.[N].access_infos.[N].server_ipv6
    string    编码服务访问的内网IPv6 IP（新增）。
  encode_servers.[N].encode_server_ipv6
    string    编码服务IPv6地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "encode_servers": [
    {
      "access_infos": [
        {
          "access_ip": "10.154.119.231",
          "access_port": 6902,
          "intranet_ip": "172.31.240.115",
          "listen_port": 6902,
          "public_ip": "10.154.119.231",
          "server_ip": "172.31.240.115",
          "server_ipv6": "2001:db8:a583:b62:e5ea:4a6b:de7b:f97d",
          "type": "port1"
        },
        {
          "access_ip": "172.31.240.115",
          "access_port": 6903,
          "intranet_ip": "172.31.240.115",
          "listen_port": 6903,
          "public_ip": "",
          "server_ip": "172.31.240.115",
          "server_ipv6": "2001:db8:a583:b62:e5ea:4a6b:de7b:f97d",
          "type": "port2"
        },
        {
          "access_ip": "172.31.240.115",
          "access_port": 6900,
          "intranet_ip": "172.31.240.115",
          "listen_port": 6900,
          "public_ip": "",
          "server_ip": "172.31.240.115",
          "server_ipv6": "2001:db8:a583:b62:e5ea:4a6b:de7b:f97d",
          "type": "port3"
        },
        {
          "access_ip": "100.68.0.235",
          "access_port": 6901,
          "intranet_ip": "172.31.240.115",
          "listen_port": 6901,
          "public_ip": "100.68.0.235",
          "server_ip": "172.31.240.115",
          "server_ipv6": "2001:db8:a583:b62:e5ea:4a6b:de7b:f97d",
          "type": "port4"
        }
      ],
      "encode_server_id": "00b00d1b35094f13b360cdfe15a9bfee",
      "encode_server_ip": "10.237.0.233",
      "encode_server_ipv6": "fd00::aed:e9",
      "encode_server_name": "ENCODE_SERVER_2",
      "keypair_name": "keyPair2",
      "server_id": "26fef5ef8f484e5fbd3d3974134b8091",
      "status": 1,
      "type": 0
    }
  ],
  "request_id": "4faba0b7f7cb4e829b18773718289b99"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
