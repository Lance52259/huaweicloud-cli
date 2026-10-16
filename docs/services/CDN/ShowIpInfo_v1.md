# ShowIpInfo

查询IP归属信息。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`GET /v1.0/cdn/ip-info`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ips
    required    string    query    IP地址列表，以“，”分割，最多20个。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，"all"表示所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
```

## 请求示例

```bash
hcloud CDN ShowIpInfo/v1 --cli-profile=profileName --ips=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cdn_ips.[N].ip
    string    需查询的IP地址。
  cdn_ips.[N].belongs
    boolean    是否是华为云CDN节点。（true:是华为云CDN节点，false:不是华为云CDN节点）
  cdn_ips.[N].region
    string    IP归属地省份。（Unknown:表示未知归属地）
  cdn_ips.[N].isp
    string    运营商名称。如果IP归属地未知，该字段返回null。
  cdn_ips.[N].platform
    string    平台。如果IP归属地未知，该字段返回null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cdn_ips": [
    {
      "belongs": true,
      "ip": "192.168.1.1",
      "isp": "Dianxin",
      "platform": null,
      "region": "Sichuan"
    },
    {
      "belongs": false,
      "ip": "192.168.1.2",
      "isp": null,
      "platform": null,
      "region": "Unknown"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
