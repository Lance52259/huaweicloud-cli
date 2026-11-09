# CreateDocument

创建自定义作业。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/documents`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --content
    required    string    body    作业内容，DSL语句，最大长度64KB
  --enterprise_project_id
    required    string    body    企业项目id
  --name
    required    string    body    作业名称
  --risk_level
    required    string    body    风险等级。
    - LOW：低。
    - MEDIUM：中。
    - HIGH：高。
  --description
    optional    string    body    描述
  --tags.[N].key
    optional    string    body    标签的key
  --tags.[N].value
    optional    string    body    标签的value
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC CreateDocument --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateDocument --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "content": "string",
    "description": "string",
    "enterprise_project_id": "string",
    "name": "string",
    "risk_level": "LOW",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC CreateDocument --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    创建作业，系统返回的作业id。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "DM20250701180239xxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
