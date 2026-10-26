# UpdateModelService

编辑推理服务，仅支持修改服务名称和服务描述。

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/model-service/services/{{service_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    required    string    path    **参数解释**：
    模型服务ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --service_desc
    required    string    body    服务描述
  --service_name
    required    string    body    服务名称
```

## 请求示例

```bash
hcloud OptVerse UpdateModelService/v1 --cli-profile=profileName --project_id=value --service_id=value --service_desc=value --service_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
