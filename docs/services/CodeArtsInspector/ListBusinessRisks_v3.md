# ListBusinessRisks

获取网站业务风险扫描结果

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/webscan/results/business-risk`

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
hcloud CodeArtsInspector ListBusinessRisks/v3 --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    业务风险总数
  data.[N].risk_id
    string    业务风险ID
  data.[N].risk_url
    string    有风险的URL
  data.[N].risk_type
    string    业务风险类型:
      * text - 不合规文字
      * image - 不合规图片
      * dead_link - 不合规链接（死链）
      * dark_link - 不合规链接（暗链）
      * business_risk - 业务风险
  data.[N].find_time
    string    业务风险发现时间
  data.[N].risk_content
    string    业务风险内容
  data.[N].risk_status
    string    漏洞状态:
      * repairing - 未修复
      * repaired - 已修复
      * false_report - 误报，已忽略
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "find_time": "2021-09-18 16:26:24",
      "risk_content": "http://evilllllllllll.com/code.txt700",
      "risk_id": "fff18e42a6deeffb83f9e37f741e687ed2a3dd1a",
      "risk_status": "repairing",
      "risk_type": "dead_link",
      "risk_url": "https://127.0.0.1:8080/links/index.php1"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
