# CreateAuthorizeTxtRecord

当创建子域名时提示“域名与其他租户冲突，你需要添加TXT授权校验”，通过调用当前接口生成子域名授权的TXT记录验证信息。

**[公网域名为全局资源，请选择“华北-北京四（cn-north-4）”区域调用。](tag:hws)**
**[公网域名为全局资源，请选择“亚太-新加坡（ap-southeast-3）”区域调用。](tag:hws_hk)**

> TXT记录验证信息生成后，请前往主域名所属的DNS服务商处添加相应的TXT类型解析记录，主机记录和记录值与验证信息保持一致。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2/authorize-txtrecord`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --zone_name
    required    string    body    **参数解释：**
    待创建的子域名。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud DNS CreateAuthorizeTxtRecord --cli-profile=profileName --zone_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    授权请求ID。
    **取值范围：**
    不涉及。
  zone_name
    string    **参数解释：**
    待创建的子域名。
    **取值范围：**
    不涉及。
  record.host
    string    **参数解释：**
    解析记录的主机记录。
    **取值范围：**
    不涉及。
  record.value
    string    **参数解释：**
    解析记录的记录值。
    **取值范围：**
    不涉及。
  status
    string    **参数解释：**
    授权状态。
    **取值范围：**
    - CREATED：已创建
    - VERIFIED：已验证
  second_level_zone_name
    string    **参数解释：**
    子域名所属的二级域名。
    **取值范围：**
    不涉及。
  created_at
    string    **参数解释：**
    创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
  updated_at
    string    **参数解释：**
    更新时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2016-11-17T11:56:03.439",
  "id": "a86dba5800434cc6a1bb69d5e86f3ca3",
  "record": {
    "host": "authorize-aa6c2459738d403daf37a3b206197ea1",
    "value": "a86dba5800434cc6a1bb69d5e86f3ca3"
  },
  "second_level_zone_name": "example.com.",
  "status": "CREATED",
  "updated_at": "2016-11-17T11:56:03.439",
  "zone_name": "www.example.com."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
