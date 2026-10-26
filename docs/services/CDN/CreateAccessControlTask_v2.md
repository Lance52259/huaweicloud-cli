# CreateAccessControlTask

创建封禁/解禁URL任务，如需使用本接口，请提交工单申请。
- 单租户调用频率：10次/s。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/content/access-control-urls/{{action}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CDN CreateAccessControlTask/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN CreateAccessControlTask/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN CreateAccessControlTask/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
