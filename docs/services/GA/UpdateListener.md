# UpdateListener

更新监听器。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`PUT /v1/listeners/{{listener_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --listener_id
    required    string    path    监听器ID。
  --listener.client_affinity
    optional    string    body    客户端亲和性，取值：
    - SOURCE_IP：按源IP保持会话。
    - NONE：关闭。
  --listener.description
    optional    string    body    监听器的描述信息，取值范围：0~255个字符之间，禁止输入字符：<>。
  --listener.name
    optional    string    body    监听器名称，取值范围：1~64个字符之间，只能由数字、字母、中划线和中文组成。
  --listener.port_ranges.[N].from_port
    optional    integer    body    起始端口。
  --listener.port_ranges.[N].to_port
    optional    integer    body    结束端口。
```

## 请求示例

1. 执行 `hcloud GA UpdateListener --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA UpdateListener --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "listener": {
      "client_affinity": "value",
      "description": "value",
      "name": "value",
      "port_ranges": [
        {
          "from_port": 1,
          "to_port": 1
        }
      ]
    }
  },
  "path": {
    "listener_id": "value"
  }
}
```

```bash
hcloud GA UpdateListener --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "listener": {
    "accelerator_id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
    "client_affinity": "SOURCE_IP",
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "listener description new",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "frozen_info": {
      "effect": 1,
      "scene": [
        "ARREAR",
        "POLICE"
      ],
      "status": 2
    },
    "id": "1b11747a-b139-492f-9692-2df0b1c87193",
    "name": "listenerNameNew",
    "port_ranges": [
      {
        "from_port": 5000,
        "to_port": 5200
      }
    ],
    "protocol": "TCP",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "tagKey",
        "value": "tagValue"
      }
    ],
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
