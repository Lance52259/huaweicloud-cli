# ShowOpenSourceReport

根据任务ID获取开源漏洞分析报告

- 云服务：DevSecurity（DevSecurity）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sbc/task/report/opensource`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    query    任务ID，创建任务时返回的ID
```

## 请求示例

```bash
hcloud DevSecurity ShowOpenSourceReport --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    object    响应信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "components": [
      {
        "display_lifecycle": "",
        "display_priority": "D",
        "extended_objects": [
          {
            "confidence": "1.0",
            "full_path": [
              "cglib.jar"
            ],
            "matching_method": "pom",
            "name": "cglib.jar",
            "sha1": "c956b9f9708af5901e9cf05701e9b2b1c25027cc",
            "timestamp": 1689215071,
            "type": ""
          }
        ],
        "licenses": [
          "Apache License V2.0"
        ],
        "name": "cglib",
        "object_num": 1,
        "objects": [
          "cglib.jar"
        ],
        "version": "3.3.0",
        "vuln_num": 0,
        "vulns": []
      }
    ],
    "creator": "aa01075476d04508b7d3162e29dcd52d",
    "end_time": "2023-07-13 10:29:34",
    "filename": "cglib.jar",
    "id": "aacc1797-be8c-4b99-90fc-5513320d98d2",
    "release_info": {
      "plat_version": "2.0",
      "vuln_database_version": "2024-02-22"
    },
    "report": "https://xxx",
    "sha1": "c956b9f9708af5901e9cf05701e9b2b1c25027cc",
    "start_time": "2023-07-13 10:29:11",
    "status": "R",
    "summary": {
      "comp_detail": {
        "no_known_vuln_comp": 1,
        "vulnerable_comp": 0
      },
      "vuln_detail": {
        "critical": 0,
        "critical_remaining": 0,
        "major": 0,
        "major_remaining": 0,
        "minor": 0,
        "minor_remaining": 0
      }
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
