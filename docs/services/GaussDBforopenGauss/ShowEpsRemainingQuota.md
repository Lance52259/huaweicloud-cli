# ShowEpsRemainingQuota

获取企业项目剩余配额。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/enterprise-projects/remaining-quotas`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --eps_tags.[N]
    required    array<string>    body    EPS标签
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss ShowEpsRemainingQuota --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ShowEpsRemainingQuota --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "eps_tags": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforopenGauss ShowEpsRemainingQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  eps_remaining_quotas.[N].eps_tag
    string    **参数解释**:
    企业项目ID。
    **取值范围**:
    不涉及。
  eps_remaining_quotas.[N].instance_eps_quota
    integer    **参数解释**:
    实例配额。
    **取值范围**:
    不涉及。
  eps_remaining_quotas.[N].cpu_eps_quota
    integer    **参数解释**:
    CPU配额。
    **取值范围**:
    不涉及。
  eps_remaining_quotas.[N].mem_eps_quota
    integer    **参数解释**:
    内存配额。
    **取值范围**:
    不涉及。
  eps_remaining_quotas.[N].volume_eps_quota
    integer    **参数解释**:
    存储空间配额。
    **取值范围**:
    不涉及。
  eps_remaining_quotas.[N].instance_eps_remaining_quota
    integer    **参数解释**:
    实例剩余配额。
    **取值范围**:
    不涉及。
  eps_remaining_quotas.[N].cpu_eps_remaining_quota
    integer    **参数解释**:
    CPU剩余配额。
    **取值范围**:
    不涉及。
  eps_remaining_quotas.[N].mem_eps_remaining_quota
    integer    **参数解释**:
    内存剩余配额。
    **取值范围**:
    不涉及。
  eps_remaining_quotas.[N].volume_eps_remaining_quota
    integer    **参数解释**:
    存储空间剩余配额。
    **取值范围**:
    不涉及。
  job_id
    string    **参数解释**:
    任务ID。
    **取值范围**:
    不涉及。
  total_count
    integer    **参数解释**:
    返回的企业项目个数。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "eps_quota_remaining": [
    {
      "cpu_eps_quota": -1,
      "cpu_eps_remaining_quota": 2147483647,
      "eps_tag": "0",
      "instance_eps_quota": -1,
      "instance_eps_remaining_quota": 2147483647,
      "mem_eps_quota": -1,
      "mem_eps_remaining_quota": 2147483647,
      "volume_eps_quota": -1,
      "volume_eps_remaining_quota": 2147483647
    }
  ],
  "job_id": "7328736d-267e-4969-8202-1be71579406e",
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
