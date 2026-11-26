# CreateTrustedKeySpace

用于创建密钥空间

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/key-spaces`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keyspace_name
    required    string    body    **参数解释：**
    密钥空间名称
    **约束限制：**
    不涉及
    **取值范围：**
    1-255
    **默认取值：**
    不涉及
  --description
    optional    string    body    **参数解释：**
    密钥空间描述信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --keystore_id
    optional    string    body    **参数解释：**
    密钥空间关联的密钥库ID,仅type为2或3时必填，关联的密钥库ID需要和类型匹配
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --type
    optional    string    body    **参数解释：**
    密钥空间类型
    **约束限制：**
    不涉及
    **取值范围：**
    - 1 默认密钥空间
    - 2 专属加密集群密钥空间
    - 3 外部密钥存储密钥空间
    **默认取值：**
    1
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KMS CreateTrustedKeySpace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KMS CreateTrustedKeySpace --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "keyspace_name": "string",
    "keystore_id": "string",
    "type": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KMS CreateTrustedKeySpace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  keyspace_id
    string    **参数解释：**
    创建的密钥空间ID
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "keyspace_id": "9af20007-2435-4780-a2ee-e381b72d6bb8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
