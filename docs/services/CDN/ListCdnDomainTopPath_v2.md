# ListCdnDomainTopPath

查询TOP100 Path访问明细。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/statistics/top-path`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_name
    required    string    query    **参数解释：**
    域名列表
    > 如果域名在查询时间段内无数据，结果将不返回该域名的信息
    
    **约束限制：**
    仅支持查询已经在CDN创建成功的域名
    **取值范围：**
    - all表示查询名下全部域名
    - 多个域名以逗号（半角）分隔，如：www.test1.com,www.test2.com
    
    **默认取值：**
    不涉及
  --end_time
    required    integer    query    **参数解释：**
    查询结束时间戳
    **约束限制：**
    该参数只能传0点毫秒时间戳
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --start_time
    required    integer    query    **参数解释：**
    查询起始时间戳
    **约束限制：**
    该参数只能传0点毫秒时间戳
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --stat_type
    required    string    query    **参数解释：**
    统计指标类型
    **约束限制：**
    不涉及
    **取值范围：**
    - flux：流量
    - req_num：请求数
    
    **默认取值：**
    不涉及
  --service_area
    optional    string    query    **参数解释：**
    服务范围
    **约束限制：**
    不涉及
    **取值范围：**
    - mainland_china：中国大陆
    - outside_mainland_china：中国大陆境外
    - global：全球
    
    **默认取值：**
    global：全球
  --user_domain_id
    optional    string    query    **参数解释：**
    域名所属账号的domain_id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN ListCdnDomainTopPath/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ListCdnDomainTopPath/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "domain_name": "www.test1.com",
    "end_time": 1,
    "service_area": "value",
    "start_time": 1,
    "stat_type": "value",
    "user_domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN ListCdnDomainTopPath/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  top_path_summary.[N].path
    string    **参数解释：**
    top100 path访问路径
    **取值范围：**
    不涉及
  top_path_summary.[N].value
    integer    **参数解释：**
    top100 path访问次数
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "top_path_summary": [
    {
      "path": "statistics-collision-domain.autotest.com/collision",
      "value": 47677117273000
    },
    {
      "path": "test1.statistics-design.com/path1",
      "value": 47677117273000
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
