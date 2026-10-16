# ShowDomain

查询直播域名

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/domain`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain
    optional    string    query    直播域名，如果不设置此字段，则返回租户所有的域名信息
  --enterprise_project_id
    optional    string    query    企业项目ID，如果不设置此字段，则不进行该字段过滤，返回所有域名信息
```

## 请求示例

```bash
hcloud Live ShowDomain/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    number    查询结果的总数量
  domain_info.[N].domain
    string    直播域名
  domain_info.[N].domain_type
    string    域名类型
  domain_info.[N].vendor
    string    CDN厂商
  domain_info.[N].region
    string    直播所属直播中心
  domain_info.[N].domain_cname
    string    直播域名的CName
  domain_info.[N].status
    string    直播域名的状态
  domain_info.[N].related_domain
    string    播放域名关联的推流域名（只有domain_type为pull的时候有效）
  domain_info.[N].create_time
    string    域名创建时间，格式：yyyy-mm-ddThh:mm:ssZ，UTC时间
  domain_info.[N].status_describe
    string    状态描述
  domain_info.[N].service_area
    string    域名应用区域
    - mainland_china表示中国大陆区域
    - outside_mainland_china表示中国大陆以外区域
    - global表示全球加速区域
  domain_info.[N].enterprise_project_id
    string    企业项目ID
  domain_info.[N].pull_protocol
    string    域名支持的拉流协议；仅domain_type为pull时生效。若不填写此字段，视为默认支持FLV、RTMP拉流协议
    - flv_rtmp表示支持FLV、RTMP协议
    - hls表示支持HLS协议
  domain_info.[N].is_ipv6
    boolean    IPV6开关是否开启，默认关闭，true为开启；false或空为关闭
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_info": [
    {
      "create_time": "2020-01-19T02:57:00Z",
      "domain": "play.example.huawei.com",
      "domain_cname": "play.example.huawei.com.c.cdnhwc3.com",
      "domain_type": "pull",
      "region": "cn-north-1",
      "related_domain": "publish.example.huawei.com",
      "service_area": "mainland_china",
      "status": "on",
      "status_describe": "arrear",
      "vendor": "uCDN"
    },
    {
      "create_time": "2020-01-19T02:58:00Z",
      "domain": "publish.example.huawei.com",
      "domain_cname": "publish.example.huawei.com.c.cdnhwc3.com",
      "domain_type": "push",
      "region": "cn-north-1",
      "related_domain": "",
      "service_area": "mainland_china",
      "status": "on",
      "status_describe": "arrear",
      "vendor": "Tencent"
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "LIVE.103011019",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
