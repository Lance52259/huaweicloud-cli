# ListSignatureDetails

该接口用于用户查询已创建的短信签名信息。

- 云服务：MSGSMS（MSGSMS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/msgsms/signatures`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_name
    optional    string    query    应用名称
  --end_time
    optional    string    query    结束时间
  --limit
    optional    integer    query    数量
  --offset
    optional    integer    query    偏移量
  --signature_id
    optional    string    query    签名ID
  --signature_name
    optional    string    query    签名名称
  --signature_type
    optional    string    query    签名类型。支持枚举值：
    1. VERIFY_CODE_TYPE: 验证码类
    2. PROMOTION_TYPE: 推广类
    3. NOTIFY_TYPE: 通知类
  --site
    optional    string    query    地域
  --sort_dir
    optional    string    query    排序方式
    1. desc：降序
    2. asc：升序
  --sort_key
    optional    string    query    排序字段
  --start_time
    optional    string    query    开始时间
  --status
    optional    string    query    状态
    1. PENDING_REVIEW：待签名审核
    2. PROCESSING：内容审核通过，签名处理中
    3. REVIEW_PASSED：处理完毕(待补充资质)，该状态仅针对存量签名补充资质有效。在该状态下，用户可发送短信，但发送短信可能会由于运营商资质管控而失败
    4. REVIEW_NOT_PASS：审核不通过
    5. TO_BE_ACTIVATED：待激活
    6. PENDING_ACTIVATE：激活审核中
    7. PENDING_QUALIFICATION_REVIEW：待资质审核，该状态下，用户不可发送短信
    8. REAL_NAME_REGISTRATING：实名报备中，该状态下，用户不可发送短信
    9. REVIEW_PASSED_QUALIFICATION_PROCESSING：处理完毕(资质审核中)，该状态仅针对存量签名补充资质有效。在该状态下，用户可发送短信，但发送短信可能会由于运营商资质管控而失败
    10. REVIEW_PASSED_REAL_NAME_REGISTRATING：处理完毕(实名报备中)，该状态仅针对存量签名补充资质有效。在该状态下，用户可发送短信，但发送短信可能会由于运营商资质管控而失败
    11. REVIEW_PASSED_REAL_NAME_REGISTRATE_FAIL：处理完毕(实名报备失败)，该状态仅针对存量签名补充资质有效。在该状态下，用户可发送短信，但发送短信可能会由于运营商资质管控而失败
    12. REVIEW_PROCESSING_COMPLETED：处理完毕
```

## 请求示例

1. 执行 `hcloud MSGSMS ListSignatureDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MSGSMS ListSignatureDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "signature_id": "value",
    "signature_name": "value",
    "signature_type": "value",
    "site": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud MSGSMS ListSignatureDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    签名主键id，用于获取、修改、删除、申请激活签名的唯一标识
  results.[N].create_time
    string    创建时间[yyyy-MM-dd HH:mm:ss]
  results.[N].update_time
    string    更新时间[yyyy-MM-dd HH:mm:ss]
  results.[N].customer_id
    string    租户customer id
  results.[N].tenant.customer_id
    string    租户custom id
  results.[N].tenant.customer_name
    string    租户custom name
  results.[N].tenant.enterprise_name
    string    租户企业名称
  results.[N].signature_name
    string    签名名称
  results.[N].signature_id
    string    签名id
  results.[N].signature_type
    string    签名类型
  results.[N].app_name
    string    应用名称
  results.[N].apply_desc
    string    申请描述
  results.[N].channel_num
    string    国内短信通道号，仅当签名审核成功，运营人员配置完成后返回。
  results.[N].review_desc
    string    审核意见
  results.[N].file_id
    string    文件id
  results.[N].status
    string    签名状态
  results.[N].site
    string    站点
  results.[N].signature_source
    integer    签名来源
  results.[N].is_involved_third
    string    是否涉及第三方权益
  results.[N].power_attorney_file_id
    string    授权委托书文件ID
  results.[N].urge_status
    string    催审状态
  results.[N].urge_time
    string    催审时间
  results.[N].urge_desc
    string    催审描述
  results.[N].app_key
    string    应用key
  results.[N].source_title_content
    string    标题内容
  results.[N].signature_usage
    string    签名用途
  results.[N].qualification_id
    string    资质ID
  results.[N].qualification_name
    string    资质名
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    "string"
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
