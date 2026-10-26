# UpdateListener

更新监听器。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`PUT /v1/listeners/{{listener_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud GA UpdateListener --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA UpdateListener --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GA UpdateListener --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
