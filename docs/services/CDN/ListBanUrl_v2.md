# ListBanUrl

查询已封禁的URL，如需使用本接口，请提交工单申请。
- 单租户调用频率：30次/s。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/content/ban-urls`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CDN ListBanUrl/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ListBanUrl/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud CDN ListBanUrl/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
