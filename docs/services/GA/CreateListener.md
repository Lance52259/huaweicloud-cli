# CreateListener

创建监听器。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`POST /v1/listeners`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --listener.accelerator_id
    required    string    body    全球加速实例ID。
  --listener.name
    required    string    body    监听器名称，取值范围：1~64个字符之间，只能由数字、字母、中划线和中文组成。
  --listener.port_ranges.[N].from_port
    required    integer    body    起始端口。
  --listener.port_ranges.[N].to_port
    required    integer    body    结束端口。
  --listener.protocol
    required    string    body    监听的网络传输协议类型。
    取值范围：TCP、UDP
  --listener.client_affinity
    optional    string    body    客户端亲和性，取值：
    - SOURCE_IP：按源IP保持会话。
    - NONE：关闭。
  --listener.description
    optional    string    body    监听器的描述信息，取值范围：0~255个字符之间，禁止输入字符：<>。
  --listener.tags.[N].key
    optional    string    body    标签键，取值范围：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）。
    - 可用 UTF-8 格式表示的字母（包含中文）、数字和空格，以及以下字符_ . : = + - @。
    - _sys_开头属于系统标签，租户不能输入。
  --listener.tags.[N].value
    optional    string    body    标签值，取值范围：
    - 长度0~255个字符（中文也可以输入255个字符）。
    - 可用 UTF-8 格式表示的字母（包含中文）、数字和空格，以及以下字符_ . : / = + - @。
    - 资源标签值可以为空（empty or null）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GA CreateListener --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA CreateListener --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "listener": {
      "accelerator_id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
      "client_affinity": "SOURCE_IP",
      "description": "Listener description",
      "name": "Listener1",
      "port_ranges": [
        {
          "from_port": 4000,
          "to_port": 4200
        }
      ],
      "protocol": "TCP",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ]
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GA CreateListener --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  listener.id
    string    监听器ID。
  listener.name
    string    监听器名称，取值范围：1~64个字符之间，只能由数字、字母、中划线和中文组成。
  listener.description
    string    监听器的描述信息，取值范围：0~255个字符之间，禁止输入字符：<>。
  listener.protocol
    string    监听的网络传输协议类型。
    取值范围：TCP、UDP
  listener.status
    string    配置状态，取值：
    - ACTIVE：运行中
    - PENDING：待定
    - ERROR：错误
    - DELETING：正在删除
  listener.port_ranges.[N].from_port
    integer    起始端口。
  listener.port_ranges.[N].to_port
    integer    结束端口。
  listener.client_affinity
    string    客户端亲和性，取值：
    - SOURCE_IP：按源IP保持会话。
    - NONE：关闭。
  listener.accelerator_id
    string    全球加速实例ID。
  listener.created_at
    string    创建时间。
  listener.updated_at
    string    更新时间。
  listener.domain_id
    string    租户ID。
  listener.frozen_info.status
    integer    云服务或资源实例状态，取值：
    - 0：解冻/正常（云服务恢复正常）。
    - 1：冻结（资源和数据会保留，但租户无法再正常使用云服务）。
    - 2：删除/终止（资源和数据将清除）。
  listener.frozen_info.effect
    integer    在冻结/解冻操作下，取值：
    - 1（默认值）：冻结可释放。
    - 2：冻结不可释放。
    - 3：冻结后不可续费。
  listener.frozen_info.scene.[N]
    array<string>    更新云服务状态的业务场景，取值：
    - ARREAR（默认值）：欠费场景。为正常的运营业务场景，包括包周期资源到期、按需资源扣费失败。
    - POLICE：公安冻结场景。
    - ILLEGAL：违规冻结场景。
    - VERIFY：客户未实名认证冻结场景。
    - PARTNER：合作伙伴冻结（合作伙伴冻结子客户资源）。
  listener.tags.[N].key
    string    标签键，取值范围：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）。
    - 可用 UTF-8 格式表示的字母（包含中文）、数字和空格，以及以下字符_ . : = + - @。
    - _sys_开头属于系统标签，租户不能输入。
  listener.tags.[N].value
    string    标签值，取值范围：
    - 长度0~255个字符（中文也可以输入255个字符）。
    - 可用 UTF-8 格式表示的字母（包含中文）、数字和空格，以及以下字符_ . : / = + - @。
    - 资源标签值可以为空（empty or null）。
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "listener": {
    "accelerator_id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
    "client_affinity": "SOURCE_IP",
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "listener description",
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
    "name": "listenerName",
    "port_ranges": [
      {
        "from_port": 4000,
        "to_port": 4200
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
