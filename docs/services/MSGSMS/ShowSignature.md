# ShowSignature

该接口用于用户查询签名详情信息。

- 云服务：MSGSMS（MSGSMS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/msgsms/signatures/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    签名ID
```

## 请求示例

```bash
hcloud MSGSMS ShowSignature --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    签名主键id，用于获取、修改、删除、申请激活签名的唯一标识
  create_time
    string    创建时间[yyyy-MM-dd HH:mm:ss]
  update_time
    string    更新时间[yyyy-MM-dd HH:mm:ss]
  customer_id
    string    租户customer id
  tenant.customer_id
    string    租户custom id
  tenant.customer_name
    string    租户custom name
  tenant.enterprise_name
    string    租户企业名称
  signature_name
    string    签名名称
  signature_id
    string    签名id
  signature_type
    string    签名类型
  app_name
    string    应用名称
  apply_desc
    string    申请描述
  channel_num
    string    国内短信通道号，仅当签名审核成功，运营人员配置完成后返回。
  review_desc
    string    审核意见
  file_id
    string    文件id
  status
    string    签名状态
  site
    string    站点
  signature_source
    integer    签名来源
  is_involved_third
    string    是否涉及第三方权益
  power_attorney_file_id
    string    授权委托书文件ID
  urge_status
    string    催审状态
  urge_time
    string    催审时间
  urge_desc
    string    催审描述
  app_key
    string    应用key
  source_title_content
    string    标题内容
  signature_usage
    string    签名用途
  qualification_id
    string    资质ID
  qualification_name
    string    资质名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
