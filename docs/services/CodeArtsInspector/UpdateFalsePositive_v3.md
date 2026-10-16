# UpdateFalsePositive

更新网站扫描漏洞的误报状态

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/webscan/vulnerability/false-positive`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vuln_id
    required    string    body    漏洞ID
  --provider
    optional    string    body    误报确认人
  --reason
    optional    string    body    误报确认理由
  --vuln_status
    optional    string    body    对漏洞的操作:
      * false_report - 更新漏洞状态为误报，并忽略
      * repairing - 更新漏洞状态未修复
```

## 请求示例

1. 执行 `hcloud CodeArtsInspector UpdateFalsePositive/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsInspector UpdateFalsePositive/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "provider": "value",
    "reason": "value",
    "vuln_id": "value",
    "vuln_status": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsInspector UpdateFalsePositive/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  info_code
    string    状态码:
      * success - 成功
      * failure - 失败
  info_description
    string    返回的提示信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "info_code": "success",
  "info_description": "Operation succeeded"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
