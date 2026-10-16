# CreateAccessControlTask

创建封禁/解禁URL任务，如需使用本接口，请提交工单申请。
- 单租户调用频率：10次/s。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/content/access-control-urls/{{action}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --action
    required    string    path    **参数解释：**
    操作类型，
    **约束限制：**
    不涉及
    **取值范围：**
    - ban：禁用
    - unban：解禁
    
    **默认取值：**
    不涉及
  --access_control_urls.urls.[N]
    required    array<string>    body    URL必须带有“http://”或“https://”，单次最多输入1000个url。
  --access_control_urls.ban_duration
    optional    integer    body    URL封禁天数，默认7天，取值范围1-30。
```

## 请求示例

1. 执行 `hcloud CDN CreateAccessControlTask/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN CreateAccessControlTask/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "access_control_urls": {
      "ban_duration": 1,
      "urls": [
        {}
      ]
    }
  },
  "path": {
    "action": "value"
  }
}
```

```bash
hcloud CDN CreateAccessControlTask/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "71xxxxxxxxxxxxxxxxxxxxxxxxxxxxff"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
