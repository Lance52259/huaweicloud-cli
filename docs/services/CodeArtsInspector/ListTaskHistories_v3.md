# ListTaskHistories

获取网站漏洞扫描的历史扫描任务

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/webscan/tasks/histories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_id
    required    string    query    网站域名ID
  --limit
    optional    integer    query    分页查询，每页显示的条目数量
  --offset
    optional    integer    query    分页查询，偏移量，表示从此偏移量开始查询
```

## 请求示例

```bash
hcloud CodeArtsInspector ListTaskHistories/v3 --cli-profile=profileName --project_id=value --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    网站历史扫描任务总数
  data.[N]
    array<string>    网站历史扫描任务列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "create_time": "2021-09-18 16:26:24",
      "domain_name": "127.0.0.1:8080",
      "end_time": "2021-09-18 17:00:00",
      "pack_num": 5,
      "progress": 100,
      "reason": "Successful. Your website is very safe!",
      "safe_level": "safety",
      "score": 100,
      "start_time": "2021-09-18 16:26:24",
      "statistics": {
        "high": 0,
        "hint": 0,
        "low": 0,
        "middle": 0
      },
      "task_id": "017281b97c9845b08174895992ba179643028",
      "task_name": "测试任务1",
      "task_settings": {
        "task_config": {
          "cve_check": false,
          "malicious_code": false,
          "malicious_link": false,
          "picture_check": false,
          "port_scan": false,
          "scan_mode": "normal",
          "text_check": false,
          "weak_pwd_scan": false
        }
      },
      "task_status": "success",
      "task_type": "normal",
      "url": "https://127.0.0.1:8080"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
