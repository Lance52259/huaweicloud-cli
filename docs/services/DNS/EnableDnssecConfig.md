# EnableDnssecConfig

开启公网域名的DNSSEC。

**[公网域名为全局资源，请选择“华北-北京四（cn-north-4）”区域调用。](tag:hws)**
**[公网域名为全局资源，请选择“亚太-新加坡（ap-southeast-3）”区域调用。](tag:hws_hk)**

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2/zones/{{zone_id}}/enable-dnssec`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --zone_id
    required    string    path    公网域名的ID。
```

## 请求示例

```bash
hcloud DNS EnableDnssecConfig --cli-profile=profileName --zone_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  zone_name
    string    **参数解释：**
    域名。
    **取值范围：**
    不涉及。
  key_tag
    integer    **参数解释：**
    密钥标签。
    **取值范围：**
    不涉及。
  flag
    integer    **参数解释：**
    旗标。
    **取值范围：**
    不涉及。
  digest_algorithm
    string    **参数解释：**
    摘要算法。
    **取值范围：**
    不涉及。
  digest_type
    integer    **参数解释：**
    摘要算法类型。
    **取值范围：**
    不涉及。
  digest
    string    **参数解释：**
    摘要。
    **取值范围：**
    不涉及。
  signature
    string    **参数解释：**
    签名算法。
    **取值范围：**
    不涉及。
  signature_type
    integer    **参数解释：**
    签名算法类型。
    **取值范围：**
    不涉及。
  ksk_public_key
    string    **参数解释：**
    公有密钥。
    **取值范围：**
    不涉及。
  ds_record
    string    **参数解释：**
    DS记录。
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
  status
    string    **参数解释：**
    状态。
    **取值范围：**
    - ENABLE：启用
    - DISABLE：关闭
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "created_at": "2023-11-17T12:03:17.827",
  "digest": "2cb6a21bc5ea1622a24d35b94d171dcc06523daf708f6eb08c3358608e84f51c",
  "digest_algorithm": "SHA256",
  "digest_type": 2,
  "ds_record": "example.com. 300 IN DS 46576 13 2 2cb6a21bc5ea1622a24d35b94d171dcc06523daf708f6eb08c3358608e84f51c",
  "flag": 257,
  "key_tag": 46576,
  "ksk_public_key": "M7/fjwRNXwWsBxjIMZ2KzxEQ+DnhZ8pbPTn8VCcPKdrDhvV750DkFdXhuXRMLFHrXI9xjIVUugtVKgmdPIEf8w==",
  "signature": "ECDSAP256SHA256",
  "signature_type": 13,
  "status": "ENABLE",
  "updated_at": "2023-11-17T12:03:17.827",
  "zone_name": "example.com."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
