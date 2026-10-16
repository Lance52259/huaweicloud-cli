# ListEndPoints

查询服务端点（endpoint）列表


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/serviceaccess/v3.0/endpoints`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cloud_infra_id
    required    string    query    资源池 ID，长度范围0~64字符。
  --service_name
    optional    string    query    服务名称，长度范围0~64字符，如nova、cinder、neutron。
  --service_type
    optional    string    query    服务类型，长度范围0~32字符。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ListEndPoints --cli-profile=profileName --cloud_infra_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoints": [
    {
      "cloud_infra_id": "NFVI_xian-alpha-2",
      "deploy_region": "1",
      "domainname": "*.*.*.*",
      "enabled": true,
      "id": "17a8e5d9f3f343e4ab633b0f74b3485a",
      "ip": "x.x.x.x",
      "name": null,
      "port": "443",
      "region_id": "xian-alpha-2",
      "service_id": "380b128f973f4db9a728cad12a983683",
      "service_name": "ironic",
      "service_type": "baremetal",
      "type": "NFVI",
      "url": "https://*.*.*.*:443",
      "version": "V100R006C10SPC300"
    },
    {
      "cloud_infra_id": "NFVI_xian-alpha-2",
      "deploy_region": "1",
      "domainname": "*.*.*.*",
      "enabled": true,
      "id": "28a873c97445495fb5229f46adae2c2b",
      "ip": "x.x.x.x",
      "name": null,
      "port": "443",
      "region_id": "xian-alpha-2",
      "service_id": "0ee885ef239e4bf7b7764468fd3eeb96",
      "service_name": "nova-ext",
      "service_type": "compute-ext",
      "type": "NFVI",
      "url": "https://*.*.*.*:443/v1.0",
      "version": "V100R006C10SPC300"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
