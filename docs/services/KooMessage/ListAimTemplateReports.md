# ListAimTemplateReports

根据用户指定过滤条件查询指定智能信息模板的解析次数。当日数据需要次日16:00之后才能查询到。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim/template-reports/query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --begin_time
    required    string    body    模板报表查询开始时间。样例：2019-10-12T07:20:50.522Z。
    
    >开始时间和结束时间最多间隔90天，超出时间限制返回为空。
  --end_time
    required    string    body    模板报表查询结束时间。样例：2019-10-12T07:20:50.522Z。
    
    >开始时间和结束时间最多间隔90天，超出时间限制返回为空。
  --tpl_ids.[N]
    required    array<string>    body    智能信息模板ID列表，一次最多请求100个。
  --factory_type.[N]
    optional    array<string>    body    厂商类型。不填时默认全厂商。列举值："huawei", "vivo", "oppo", "xiaomi", "meizu", "samsung"。
  --limit
    optional    integer    body    每页显示的条目数量。
  --offset
    optional    integer    body    偏移量，表示从此偏移量开始查询，offset大于等于0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMessage ListAimTemplateReports --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListAimTemplateReports --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "begin_time": "2019-10-12T07:20:50.52Z",
    "end_time": "2019-10-12T07:20:50.52Z",
    "factory_type": [
      {}
    ],
    "limit": 10,
    "offset": 10,
    "tpl_ids": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMessage ListAimTemplateReports --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  template_reports.[N].tpl_id
    string    智能信息模板ID。
  template_reports.[N].start_time
    string    统计开始时间。样例为：1970-01-01T00:00:00Z。
  template_reports.[N].resolving_times
    integer    实际已解析数。
  template_reports.[N].end_time
    string    统计结束时间。样例为：1970-01-01T00:00:00Z。
  template_reports.[N].expose_uv
    integer    消息曝光数。
  template_reports.[N].expose_pv
    integer    消息曝光次数。
  template_reports.[N].click_uv
    integer    消息点击数。
  template_reports.[N].click_pv
    integer    消息点击次数。
  page_info.offset
    integer    偏移量，表示从此偏移量开始查询，offset大于等于0。
  page_info.limit
    integer    每页显示的条目数量。
  page_info.total
    integer    总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "limit": 10,
    "offset": 0,
    "total": 1
  },
  "template_reports": [
    {
      "click_pv": 6,
      "click_uv": 3,
      "end_time": "2022-07-18T17:56:08Z",
      "expose_pv": 33,
      "expose_uv": 3,
      "resolving_times": 0,
      "start_time": "2022-06-30T00:00:00Z",
      "tpl_id": "600000001"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
