# CreatePublicIp

根据用户的请求内容，创建弹性公网IP

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/publicips`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --publicip.site_id
    required    string    body    边缘站点的ID。
  --bandwidth.bandwidth_type
    optional    string    body    带宽类型。 
    指定带宽ID，则该参数不生效。
    不指定带宽的情况下，如果当前带宽类型下没有带宽，自动在该带宽类型下创建带宽，有则使用最近创建的带宽。
  --bandwidth.id
    optional    string    body    带宽id。
  --publicip.ip_version
    optional    string    body    弹性公网IP的版本。目前IEC服务只支持4，即ipv4。
  --publicip.type
    optional    string    body    线路ID。
    不传时默认取当前站点第一条线路
```

## 请求示例

1. 执行 `hcloud IEC CreatePublicIp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC CreatePublicIp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandwidth": {
      "bandwidth_type": "value",
      "id": "value"
    },
    "publicip": {
      "ip_version": "value",
      "site_id": "value",
      "type": "value"
    }
  }
}
```

```bash
hcloud IEC CreatePublicIp --cli-profile=profileName --cli-jsonInput=request.json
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
    "bandwidth_size": 0,
    "create_time": "2021-03-16 01:52:38",
    "id": "8bdc72de-f35c-4ec6-8304-5ffee39f6054",
    "ip_version": 4,
    "operator": {
      "i18n_name": "中国电信",
      "id": "1",
      "sa": "CTCC"
    },
    "public_ip_address": "188.181.52.224",
    "site_id": "705da43d-fa20-11ea-9fb2-fa1640495574",
    "site_info": "China/华中地区/湖南/长沙市",
    "status": "PENDING_CREATE",
    "type": "5_sbgp_site1"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
