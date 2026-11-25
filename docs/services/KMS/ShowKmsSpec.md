# ShowKmsSpec

查询密钥管理标准版购买信息

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/kms/spec`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud KMS ShowKmsSpec --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    **参数解释：**
    实例ID
    **取值范围：**
    不涉及
  resource_name
    string    **参数解释：**
    资源名称
    **取值范围：**
    不涉及
  order_id
    string    **参数解释：**
    订单ID
    **取值范围：**
    不涉及
  project_id
    string    **参数解释：**
    项目ID
    **取值范围：**
    不涉及
  enterprise_project_id
    string    **参数解释：**
    企业项目ID
    **取值范围：**
    不涉及
  cmk_extend_size
    integer    **参数解释：**
    CMK扩展数量
    **取值范围：**
    不涉及
  cmk_extend_resource_id
    string    **参数解释：**
    CMK扩展资源ID
    **取值范围：**
    不涉及
  create_time
    string    **参数解释：**
    创建时间
    **取值范围：**
    不涉及
  update_time
    string    **参数解释：**
    更新时间
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cmk_extend_resource_id": "string",
  "cmk_extend_size": 0,
  "create_time": "string",
  "enterprise_project_id": "string",
  "instance_id": "string",
  "order_id": "string",
  "project_id": "string",
  "resource_name": "string",
  "update_time": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
