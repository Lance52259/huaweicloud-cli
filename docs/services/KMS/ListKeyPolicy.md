# ListKeyPolicy

查询密钥策略列表

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/kms/key-policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keyspace_id
    required    string    query    **参数解释：**
    密钥空间ID
    **约束限制：**
    满足正则表达式^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --limit
    optional    string    query    **参数解释：**
    分页参数，每一页显示的记录数
    **约束限制：**
    数字类型
    **取值范围：**
    1-100
    **默认取值：**
    50
  --marker
    optional    string    query    **参数解释：**
    分页参数，下一页的标志
    **约束限制：**
    满足正则表达式^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud KMS ListKeyPolicy --cli-profile=profileName --project_id=value --keyspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info.next_marker
    string    **参数解释：**
    下一页的marker
    **取值范围：**
    不涉及
  page_info.current_count
    integer    **参数解释：**
    本页数量
    **取值范围：**
    不涉及
  keyspace_policies.[N].policy_id
    string    **参数解释：**
    密钥策略ID
    **取值范围：**
    不涉及
  keyspace_policies.[N].policy_name
    string    **参数解释：**
    密钥策略名称
    **取值范围：**
    不涉及
  keyspace_policies.[N].keyspace_id
    string    **参数解释：**
    密钥空间ID
    **取值范围：**
    不涉及
  keyspace_policies.[N].policy.version
    string    **参数解释：**
    密钥策略版本
    **取值范围：**
    不涉及
  keyspace_policies.[N].policy.validityPeriod.start_time
    string    **参数解释：**
    密钥策略生效时间
    **取值范围：**
    不涉及
  keyspace_policies.[N].policy.validityPeriod.end_time
    string    **参数解释：**
    密钥策略截止时间
    **取值范围：**
    不涉及
  keyspace_policies.[N].policy.allowedAccessPoint.[N]
    array<string>    **参数解释：**
    允许访问的接入点ID列表
    **取值范围：**
    不涉及
  keyspace_policies.[N].policy.allowed_data_security_zone.[N]
    array<string>    **参数解释：**
    允许访问的数据安全专区ID列表
    **取值范围：**
    不涉及
  keyspace_policies.[N].description
    string    **参数解释：**
    密钥策略描述信息
    **取值范围：**
    不涉及
  keyspace_policies.[N].created_by
    string    **参数解释：**
    密钥策略创建人
    **取值范围：**
    不涉及
  keyspace_policies.[N].create_time
    string    **参数解释：**
    密钥策略创建时间
    **取值范围：**
    不涉及
  keyspace_policies.[N].last_modify_time
    string    **参数解释：**
    密钥策略最近修改时间
    **取值范围：**
    不涉及
  keyspace_policies.[N].last_access_time
    string    **参数解释：**
    密钥策略最近访问时间
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keyspace_policies": [
    "string"
  ],
  "page_info": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
