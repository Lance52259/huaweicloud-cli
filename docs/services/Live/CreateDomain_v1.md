# CreateDomain

可单独创建直播播放域名或推流域名，每个租户最多可配置64条域名记录。


- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/domain`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain
    required    string    body    直播域名
  --domain_type
    required    string    body    域名类型
    - pull表示播放域名
    - push表示推流域名
  --region
    required    string    body    直播所属的直播中心
  --enterprise_project_id
    optional    string    body    企业项目ID
  --pull_protocol
    optional    string    body    域名支持的拉流协议；仅domain_type为pull时生效。若不填写此字段，视为默认支持FLV、RTMP拉流协议
    - flv_rtmp表示支持FLV、RTMP协议
    - hls表示支持HLS协议
  --service_area
    optional    string    body    域名应用区域
    - mainland_china表示中国大陆区域
    - outside_mainland_china表示中国大陆以外区域
    - global表示全球加速区域
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live CreateDomain/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live CreateDomain/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "domain": "string",
    "domain_type": "pull",
    "enterprise_project_id": "string",
    "pull_protocol": "flv_rtmp",
    "region": "cn-north-1",
    "service_area": "mainland_china"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live CreateDomain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "create_time": "2020-01-19T02:57:00Z",
  "domain": "play.example.huawei.com",
  "domain_cname": "play.example.huawei.com.c.cdnhwc3.com",
  "domain_type": "pull",
  "region": "cn-north-1",
  "status": "configuring"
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
