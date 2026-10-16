# ShowEpsRemainingQuota

获取企业项目剩余配额。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/enterprise-projects/remaining-quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud GaussDBforopenGauss ShowEpsRemainingQuota --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ShowEpsRemainingQuota --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud GaussDBforopenGauss ShowEpsRemainingQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
