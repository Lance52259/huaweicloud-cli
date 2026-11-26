# ShowLogs

查询日志下载链接。
- 支持查询30天内的日志信息
- 单用户每秒请求不超过20次
- API整体请求每秒不超过200，否则会被限流

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/logs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_name
    required    string    query    **参数解释：**
    域名
    **约束限制：**
    只支持单个域名，如：www.test1.com
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --end_time
    optional    integer    query    **参数解释：**
    查询结束时间
    **约束限制：**
    不涉及
    **取值范围：**
    - 不包含结束时间
    - 与开始时间的最大跨度为30天
    - 时间格式为整点毫秒时间戳
    
    **默认取值：**
    开始时间加1天
  --enterprise_project_id
    optional    string    query    **参数解释：**
    企业项目id
    > 您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id
    
    **约束限制：**
    - 当用户开启企业项目功能时，该参数生效，表示查询资源所属项目
    - 当使用子账号调用接口时，该参数必传
    
    **取值范围：**
    all表示所有项目
    **默认取值：**
    不涉及
  --page_number
    optional    integer    query    **参数解释：**
    当前查询第几页
    **约束限制：**
    不涉及
    **取值范围：**
    1-65535
    **默认取值：**
    1
  --page_size
    optional    integer    query    **参数解释：**
    查询时单页数量
    **约束限制：**
    不涉及
    **取值范围：**
    1-10000
    **默认取值：**
    10
  --start_time
    optional    integer    query    **参数解释：**
    查询开始时间
    **约束限制：**
    不涉及
    **取值范围：**
    时间格式为整点毫秒时间戳
    **默认取值：**
    当天0点
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN ShowLogs/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowLogs/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "domain_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "page_number": 1,
    "page_size": 1,
    "start_time": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN ShowLogs/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数。
  logs.[N].domain_name
    string    域名名称。
  logs.[N].start_time
    integer    查询起始时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  logs.[N].end_time
    integer    查询结束时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  logs.[N].name
    string    日志文件名字。
  logs.[N].size
    integer    文件大小(Byte)。
  logs.[N].link
    string    下载链接。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "logs": [
    {
      "domain_name": "www.example.com",
      "end_time": 1502294400000,
      "link": "www.example.web",
      "name": "www.example.com-2017080315",
      "size": 4096,
      "start_time": 1501516800000
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
