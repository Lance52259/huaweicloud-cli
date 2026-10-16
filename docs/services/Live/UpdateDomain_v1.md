# UpdateDomain

修改直播播放、RTMP推流加速域名相关信息

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/domain`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain
    required    string    body    直播域名，不允许修改
  --enterprise_project_id
    optional    string    body    企业项目ID
  --status
    optional    string    body    直播域名状态，通过修改此字段，实现域名的启用和停用。注意：域名处于“配置中”状态时，不允对该域名执行启停操作。
```

## 请求示例

```bash
hcloud Live UpdateDomain/v1 --cli-profile=profileName --project_id=value --domain=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain
    string    直播域名
  domain_type
    string    域名类型
    - pull表示播放域名
    - push表示推流域名
  domain_cname
    string    直播域名的CNAME
  region
    string    直播所属直播中心
  status
    string    直播域名的状态
  create_time
    string    域名创建时间，格式：yyyy-mm-ddThh:mm:ssZ，UTC时间
  status_describe
    string    状态描述
  service_area
    string    域名应用区域
    - mainland_china表示中国大陆区域
    - outside_mainland_china表示中国大陆以外区域
    - global表示全球加速区域
  enterprise_project_id
    string    企业项目ID
  pull_protocol
    string    域名支持的拉流协议；仅domain_type为pull时生效。若不填写此字段，视为默认支持FLV、RTMP拉流协议
    - flv_rtmp表示支持FLV、RTMP协议
    - hls表示支持HLS协议
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2020-01-19T02:57:00Z",
  "domain": "play.example.huawei.com",
  "domain_cname": "play.example.huawei.com.c.cdnhwc3.com",
  "domain_type": "pull",
  "region": "cn-north-1",
  "status": "off"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
