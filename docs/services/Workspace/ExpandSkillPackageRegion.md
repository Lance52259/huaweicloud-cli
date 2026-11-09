# ExpandSkillPackageRegion

为企业自研技能包扩展新的OBS区域。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/skills/{{skill_id}}/packages/{{package_id}}/regions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言，用于国际化。
    - en-us：英文
    - zh-cn：中文
  --package_id
    required    string    path    技能包标识。
  --skill_id
    required    string    path    技能标识。
  --regions.[N].region
    required    string    body    区域标识（如 cn-north-7）。
  --regions.[N].upload_status
    required    string    body    上传状态枚举。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ExpandSkillPackageRegion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExpandSkillPackageRegion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "regions": [
      {
        "region": "cn-north-7",
        "upload_status": "UPLOADED"
      }
    ]
  },
  "path": {
    "package_id": "value",
    "skill_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ExpandSkillPackageRegion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    请求总数。
  success_count
    integer    成功数量。
  failed_count
    integer    失败数量。
  failed_details.[N].region
    string    失败的区域标识。
  failed_details.[N].error_code
    string    错误码，格式 WKS.XXXXXXXX。
  failed_details.[N].error_msg
    string    错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failed_count": 0,
  "failed_details": [],
  "success_count": 1,
  "total": 1
}
```
### 成功响应示例（HTTP 207）

```json
{
  "failed_count": 0,
  "failed_details": [
    {
      "error_code": "WKS.00312004",
      "error_msg": "OBS object not found",
      "region": "cn-north-7"
    }
  ],
  "success_count": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
