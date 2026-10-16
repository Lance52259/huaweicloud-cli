# ShowResults

获取网站漏洞扫描结果

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/webscan/results`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    query    任务ID
  --limit
    optional    integer    query    分页查询，每页显示的条目数量
  --offset
    optional    integer    query    分页查询，偏移量，表示从此偏移量开始查询
```

## 请求示例

```bash
hcloud CodeArtsInspector ShowResults/v3 --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    网站漏洞总数
  data.[N].vuln_id
    string    漏洞ID
  data.[N].domain_id
    string    网站域名ID
  data.[N].url
    string    目标网址
  data.[N].severity
    string    漏洞风险等级:
      * high - 高风险
      * middle - 中风险
      * low - 低风险
      * hint - 提示
  data.[N].vuln_status
    string    漏洞状态:
      * repairing - 未修复
      * repaired - 已修复
      * false_report - 误报，已忽略
  data.[N].vuln_class
    string    漏洞类别
  data.[N].vuln_type
    string    漏洞名称
  data.[N].description
    string    漏洞描述
  data.[N].advice
    string    修复建议
  data.[N].hit_details
    string    命中详情
  data.[N].request
    string    请求详情
  data.[N].response
    string    响应详情
  data.[N].provider
    string    漏洞确认人
  data.[N].reason
    string    漏洞忽略理由
  data.[N].find_time
    string    漏洞发现时间
  statistics.high
    integer    高危漏洞数
  statistics.middle
    integer    中危漏洞数
  statistics.low
    integer    低危漏洞数
  statistics.hint
    integer    提示危漏洞数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "advice": "Use secure anti-csrf tokens to prevent CSRF and replay.",
      "description": "Attackers can induce web visitors to send requests to servers to cause request forgery, causing loss of web visitor data.",
      "domain_id": "2ec0993b8572455aacf14b6f9288b167",
      "find_time": "2021-09-18 16:26:24",
      "hit_details": "Referer",
      "request": "The first request ------------------",
      "response": "The first response ------------------",
      "severity": "middle",
      "url": "https://127.0.0.1:8080/examples/test.html",
      "vuln_class": "CSRF",
      "vuln_id": "006e7c21dc390410c2270bf9bebf7b1e",
      "vuln_status": "repairing",
      "vuln_type": "Cross-Site Request Forgery"
    }
  ],
  "statistics": {
    "high": 0,
    "hint": 0,
    "low": 0,
    "middle": 1
  },
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
