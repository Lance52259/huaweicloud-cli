# ListPublicIps

获取弹性公网IP列表信息。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/publicips`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    查询返回弹性IP列表数量。取值范围：0~1000。
  --offset
    optional    integer    query    查询的偏移量。
  --port_id
    optional    string    query    端口ID
  --site_id
    optional    string    query    站点ID。
```

## 请求示例

1. 执行 `hcloud IEC ListPublicIps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ListPublicIps --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "port_id": "value",
    "site_id": "value"
  }
}
```

```bash
hcloud IEC ListPublicIps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    弹性公网IP数目。
  publicips.[N].id
    string    弹性公网IP唯一标识。
  publicips.[N].status
    string    弹性公网IP的状态。
  publicips.[N].port_id
    string    端口的ID。
  publicips.[N].public_ip_address
    string    弹性公网IP的地址。
  publicips.[N].private_ip_address
    string    绑定弹性公网IP的私有IP地址。
  publicips.[N].create_time
    string    创建时间。
  publicips.[N].bandwidth_id
    string    带宽的ID。
  publicips.[N].bandwidth_name
    string    带宽的名称。
  publicips.[N].bandwidth_share_type
    string    带宽的类型。
  publicips.[N].bandwidth_size
    integer    带宽的大小。
  publicips.[N].ip_version
    integer    IP版本的信息。
  publicips.[N].site_id
    string    子网所属的站点ID。
  publicips.[N].site_info
    string    子网所属的站点信息。
  publicips.[N].operator.id
    string    运营商ID。
  publicips.[N].operator.name
    string    运营商名称。
    
    取值范围：
    - chinamobile：中国移动；
    - chinaunicom：中国联通；
    - chinatelecom：中国电信。
  publicips.[N].operator.i18n_name
    string    运营商国际化名称。
  publicips.[N].operator.sa
    string    运营商的简写。
  publicips.[N].type
    string    弹性公网IP的类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "publicips": [
    {
      "bandwidth_id": "2c3a040c-7b4e-41a1-8b77-26ea7fe61548",
      "bandwidth_name": "edgeCloud_chengdu_CMCC-bandwidth-98f7",
      "bandwidth_share_type": "PER",
      "bandwidth_size": 5,
      "create_time": "2021-01-01T14:29:33Z",
      "id": "a943a83e-4920-4b8d-87bb-f777d3dce83a",
      "ip_version": 4,
      "operator": {
        "i18n_name": "中国移动",
        "id": 3,
        "sa": "CMCC"
      },
      "port_id": "5dc619ab-2246-4383-8bd7-f37e1e3b89ab",
      "private_ip_address": "192.168.0.212",
      "public_ip_address": "10.44.2.44",
      "site_id": "e3b52316-05be-11ea-bc35-286ed488d287",
      "site_info": "中国/华中地区/湖北/武汉市",
      "status": "ACTIVE"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
