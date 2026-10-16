# UpdatePublicIp

更新弹性公网IP的信息，主要用于解绑和绑定EIP和VIP之间的关系。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`PUT /v1/publicips/{{publicip_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --publicip_id
    required    string    path    弹性公网IP ID
  --publicip.port_id
    required    string    body    vip对应的port的ID可为空。当为空的时候，代表解绑原有eip的关系。不为空时，代表绑定eip和vip。
```

## 请求示例

```bash
hcloud IEC UpdatePublicIp --cli-profile=profileName --publicip_id=value --publicip.port_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  publicip.id
    string    弹性公网IP唯一标识。
  publicip.status
    string    弹性公网IP的状态。
  publicip.port_id
    string    端口的ID。
  publicip.public_ip_address
    string    弹性公网IP的地址。
  publicip.private_ip_address
    string    绑定弹性公网IP的私有IP地址。
  publicip.create_time
    string    创建时间。
  publicip.bandwidth_id
    string    带宽的ID。
  publicip.bandwidth_name
    string    带宽的名称。
  publicip.bandwidth_share_type
    string    带宽的类型。
  publicip.bandwidth_size
    integer    带宽的大小。
  publicip.ip_version
    integer    IP版本的信息。
  publicip.site_id
    string    子网所属的站点ID。
  publicip.site_info
    string    子网所属的站点信息。
  publicip.operator.id
    string    运营商ID。
  publicip.operator.name
    string    运营商名称。
    
    取值范围：
    - chinamobile：中国移动；
    - chinaunicom：中国联通；
    - chinatelecom：中国电信。
  publicip.operator.i18n_name
    string    运营商国际化名称。
  publicip.operator.sa
    string    运营商的简写。
  publicip.type
    string    弹性公网IP的类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "publicip": {
    "bandwidth_id": "6ef08c84-9260-4834-b5aa-c355b6cc2901",
    "bandwidth_name": "bandwidth-测试-勿操作",
    "bandwidth_share_type": "WHOLE",
    "bandwidth_size": 500,
    "create_time": "2021-02-25 12:31:18",
    "id": "2291e404-021e-4af0-a8a0-e1a8c1ae6f3e",
    "ip_version": 4,
    "operator": {
      "i18n_name": "中国联通",
      "id": "2",
      "sa": "CUCC"
    },
    "port_id": "bd2bc212-7369-4a7f-9c14-4dcccbf0f523",
    "private_ip_address": "172.16.0.117",
    "public_ip_address": "188.181.56.232",
    "site_id": "6813be76-7322-11ea-9ce0-286ed488d287",
    "site_info": "中国/华南地区/广东/中山市",
    "status": "ACTIVE"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
