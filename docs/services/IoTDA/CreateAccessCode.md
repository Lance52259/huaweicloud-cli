# CreateAccessCode

接入凭证是用于客户端使用AMQP等协议与平台建链的一个认证凭据。只保留一条记录，如果重复调用只会重置接入凭证，使得之前的失效。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/auth/accesscode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。
  --force_disconnect
    optional    boolean    body    **参数说明**: 是否将AMQP/MQTT连接断开
  --type
    optional    string    body    **参数说明**：接入凭证类型，默认为AMQP的接入凭证类型。
    **取值范围**：
    - [AMQP,MQTT]
```

## 请求示例

```bash
hcloud IoTDA CreateAccessCode --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  access_key
    string    接入名，随机生成8位字符串
  access_code
    string    接入凭证。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "access_code": "examples",
  "access_key": "examples"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
