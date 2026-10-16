# CreateDocument

创建自定义作业。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/documents`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud COC CreateDocument --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateDocument --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "content": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "name": "value",
    "risk_level": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  }
}
```

```bash
hcloud COC CreateDocument --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
