# ListBanUrl

查询已封禁的URL，如需使用本接口，请提交工单申请。
- 单租户调用频率：30次/s。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/content/ban-urls`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --end_time
    optional    integer    query    查询结束时间戳（毫秒），需与开始时间戳同时指定。
  --page_number
    optional    integer    query    封禁的url当前查询为第几页，取值范围为1-65535。默认值1
  --page_size
    optional    integer    query    封禁的url所显示单页最大数量，取值范围为1-50。page_size和page_number必须同时传值。默认值10.
  --start_time
    optional    integer    query    查询起始时间戳（毫秒），需与结束时间戳同时指定。
  --url
    optional    string    query    封禁的url地址。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN ListBanUrl/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ListBanUrl/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "end_time": 1,
    "page_number": 1,
    "page_size": 1,
    "start_time": 1,
    "url": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN ListBanUrl/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    查询结果总数。
  ban_urls.[N].type
    string    封禁类型。
  ban_urls.[N].url
    string    url信息。
  ban_urls.[N].create_time
    integer    创建时间戳（毫秒）。
  ban_urls.[N].modify_time
    integer    更新时间戳（毫秒）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ban_urls": [
    {
      "create_time": 1652325740318,
      "modify_time": 1652325740318,
      "type": "static",
      "url": "http://www.example.com/1.txt"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
